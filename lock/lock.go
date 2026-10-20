// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/10/19
// 描述：
//   Locker 是一个基于 key 的并发互斥锁管理器，支持按业务标识独立加锁，
//   适用于区划、用户、业务 ID 等场景，确保相同 key 的操作串行执行，
//   不同 key 的操作互不影响。
//
//   核心功能：
//   1. 按需创建：首次使用某个 key 时自动创建对应的互斥锁。
//   2. 独立隔离：相同 key 共用同一把锁，不同 key 使用不同的锁。
//   3. 并发安全：通过内部互斥锁保护锁映射表及引用计数。
//   4. Key 规范化：自动去除 key 首尾空白；空 key 统一映射为 "default"。
//   5. 锁句柄管理：支持 Acquire 获取 Guard，通过 Guard.Unlock 释放锁，
//      避免重复查找锁实例，并通过 sync.Once 防止同一 Guard 重复解锁。
//   6. 便捷执行：支持 Do 方法自动加锁和解锁。
//   7. 自动清理：支持每天在指定时间清理空闲超过设定时长的锁条目，
//      仅清理没有持锁或等待者的条目。
//   8. 生命周期管理：支持通过 Close 停止后台定时清理任务。
//
//   使用方式：
//   1. 创建锁管理器：
//      locker := lock.NewLocker()
//
//   2. 使用锁句柄：
//      guard := locker.Acquire("业务标识")
//      defer guard.Unlock()
//      // 在此处执行需要互斥的业务逻辑
//
//   3. 自动加锁和解锁：
//      locker.Do("区域编码", func() {
//          // 在此处执行需要互斥的业务逻辑
//      })
//
//   4. 自定义清理策略：
//      location, _ := time.LoadLocation("Asia/Shanghai")
//      locker := lock.NewLockerDaily(
//          30*time.Minute, // 空闲超时时间
//          "03:00",        // 每日清理时间
//          location,       // 清理任务时区
//      )
//      defer locker.Close()
//
//   5. 手动触发清理：
//      locker.Cleanup()
//
//   注意事项：
//   1. 推荐使用 Acquire 配合 Guard.Unlock，或直接使用 Do；
//      Lock 和 Unlock 仅为兼容旧代码保留，建议逐步迁移。
//   2. 同一个 key 不支持可重入加锁，持锁期间不得再次获取该 key 的锁。
//   3. Guard 应作为同一个实例使用，不要复制后作为独立锁句柄。
//   4. Do 会在回调正常返回或发生 panic 时自动释放锁。
//   5. Close 只停止后台清理任务，不会禁用锁管理器，也不会强制释放锁。
//   6. 自动清理仅删除引用计数为零且已超过空闲超时时间的条目；
//      清理任务按指定时间运行，因此条目可能在超时后继续保留一段时间。
//   7. 锁仅在当前 Locker 实例内有效，不提供跨进程或分布式互斥能力。
//   8. 空 key 和仅包含空白字符的 key 均映射为 "default"，
//      需要区分业务标识时应传入有效的非空 key。
// *****************************************************************************

package lock

import (
	"strings"
	"sync"
	"time"
)

type lockEntry struct {
	mu       sync.Mutex
	refs     int       // 正在持锁或等待获取锁的调用数量
	lastUsed time.Time // 最近一次释放锁的时间
}

type Locker struct {
	mu    sync.Mutex
	locks map[string]*lockEntry

	idle        time.Duration
	cleanupTime string
	location    *time.Location

	stopCh    chan struct{}
	closeOnce sync.Once
}

// NewLocker 每天凌晨 3 点清理空闲超过 30 分钟的锁。
func NewLocker() *Locker {
	return NewLockerDaily(
		defaultIdleTimeout,
		defaultCleanupTime,
		time.Local,
	)
}

func (r *Locker) key(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return "default"
	}
	return key
}

// acquire 先登记引用，再获取业务锁。
// 等待中的调用同样计入 refs，避免锁被清理。
func (r *Locker) acquire(key string) (string, *lockEntry) {
	key = r.key(key)

	r.mu.Lock()
	entry := r.locks[key]
	if entry == nil {
		entry = &lockEntry{}
		r.locks[key] = entry
	}
	entry.refs++
	r.mu.Unlock()

	entry.mu.Lock()
	return key, entry
}

// release 释放业务锁并减少引用计数。
func (r *Locker) release(key string, entry *lockEntry) {
	// 先释放业务锁，但暂时保留引用。
	// 清理器此时仍不能删除该 entry。
	entry.mu.Unlock()

	r.mu.Lock()
	entry.refs--
	if entry.refs == 0 {
		entry.lastUsed = time.Now()
	}
	r.mu.Unlock()
}

// Lock 锁定指定 key。
//
// Deprecated: 推荐使用 Acquire 获取锁句柄，并通过 Guard.Unlock 释放锁，
// 以便明确绑定锁实例，避免手动 Lock/Unlock 配对错误。
func (r *Locker) Lock(key string) {
	r.acquire(key)
}

// Unlock 解锁指定 key。
//
// 注意：必须与 Lock 配对使用，不能重复解锁。
// 为确保并发安全，调用方必须遵守正确的加锁、解锁配对规则。
// Deprecated: 推荐使用 Guard.Unlock 释放锁，
func (r *Locker) Unlock(key string) {
	key = r.key(key)

	r.mu.Lock()
	entry := r.locks[key]
	if entry == nil || entry.refs <= 0 {
		r.mu.Unlock()
		panic("lock: unlock of unlocked key")
	}
	r.mu.Unlock()

	r.release(key, entry)
}

// Do 对指定 key 执行互斥操作，执行结束后自动释放锁。
func (r *Locker) Do(key string, fn func()) {
	key, entry := r.acquire(key)
	defer r.release(key, entry)

	fn()
}
