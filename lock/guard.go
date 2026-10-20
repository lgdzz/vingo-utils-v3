// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/10/19
// 描述：
//   Guard 是 Locker 锁管理器提供的锁句柄，用于安全管理指定 key 的互斥锁，
//   通过绑定 Locker、key 和 lockEntry，确保解锁操作针对获取锁时对应的锁实例，
//   避免因锁条目被重新查找或替换而导致错误解锁。
//
//   功能说明：
//   1. 锁句柄：保存获取锁时对应的 Locker、key 和 lockEntry。
//   2. 自动配对：通过 Acquire 获取锁句柄，通过 Unlock 释放对应的锁。
//   3. 防止重复解锁：使用 sync.Once 确保同一个 Guard 实例最多释放一次锁。
//   4. 并发安全：同一个 Guard 实例的 Unlock 方法可以并发调用，不会重复释放锁。
//   5. 配合锁清理：通过持有原始 lockEntry，配合 Locker 的引用计数机制，
//      避免正在使用或等待中的锁被清理。
//   6. 简化调用：可以配合 defer 使用，减少遗漏 Unlock 的风险。
//
//   使用方式：
//   1. 获取锁：
//      guard := locker.Acquire("业务标识")
//      defer guard.Unlock()
//
//   2. 执行业务：
//      // 在此处执行需要互斥的业务逻辑
//
//   注意事项：
//   1. Acquire 会等待获取对应的互斥锁成功后才返回。
//   2. 必须通过 Acquire 获取有效的 Guard，不能自行构造或使用 nil Guard。
//   3. Unlock 只释放当前 Guard 对应的锁，不会释放其他 Guard 获取的锁。
//   4. 同一个 Guard 重复调用 Unlock 不会重复释放锁。
//   5. Guard 不支持复制后作为独立锁句柄使用；应始终使用同一个实例。
//   6. sync.Mutex 不支持可重入，同一业务逻辑中不要重复获取同一个 key 的锁。
//   7. Guard 仅在当前 Locker 实例内有效，不提供跨进程或分布式互斥能力。
// *****************************************************************************

package lock

import "sync"

type Guard struct {
	locker *Locker
	key    string
	entry  *lockEntry
	once   sync.Once
}

// Acquire 获取锁
func (r *Locker) Acquire(key string) *Guard {
	key, entry := r.acquire(key)
	return &Guard{
		locker: r,
		key:    key,
		entry:  entry,
	}
}

// Unlock 解锁
func (g *Guard) Unlock() {
	g.once.Do(func() {
		g.locker.release(g.key, g.entry)
	})
}
