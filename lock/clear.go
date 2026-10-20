// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/10/19
// 描述：
// *****************************************************************************

package lock

import "time"

const (
	defaultIdleTimeout = 30 * time.Minute
	defaultCleanupTime = "03:00"
)

// NewLockerDaily 创建每日定时清理的锁管理器。
//
// idleTimeout：锁的空闲超时时间。
// cleanupTime：每日清理时间，格式为 HH:mm。
// location：清理任务使用的时区。
func NewLockerDaily(
	idleTimeout time.Duration,
	cleanupTime string,
	location *time.Location,
) *Locker {
	if idleTimeout <= 0 {
		idleTimeout = defaultIdleTimeout
	}
	if location == nil {
		location = time.Local
	}

	t, err := time.Parse("15:04", cleanupTime)
	if err != nil {
		cleanupTime = defaultCleanupTime
	} else {
		cleanupTime = t.Format("15:04")
	}

	r := &Locker{
		locks:       make(map[string]*lockEntry),
		idle:        idleTimeout,
		cleanupTime: cleanupTime,
		location:    location,
		stopCh:      make(chan struct{}),
	}

	go r.cleanupLoop()
	return r
}

// Cleanup 清理空闲超时且没有持锁或等待者的条目。
func (r *Locker) Cleanup() {
	now := time.Now()

	r.mu.Lock()
	defer r.mu.Unlock()

	for key, entry := range r.locks {
		if entry.refs == 0 && now.Sub(entry.lastUsed) >= r.idle {
			delete(r.locks, key)
		}
	}
}

// cleanupLoop 每天指定时间执行一次清理。
func (r *Locker) cleanupLoop() {
	for {
		now := time.Now().In(r.location)

		parsed, _ := time.Parse("15:04", r.cleanupTime)
		next := time.Date(
			now.Year(), now.Month(), now.Day(),
			parsed.Hour(), parsed.Minute(), 0, 0,
			r.location,
		)

		if !next.After(now) {
			next = next.AddDate(0, 0, 1)
		}

		timer := time.NewTimer(time.Until(next))

		select {
		case <-timer.C:
			r.Cleanup()
		case <-r.stopCh:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return
		}
	}
}

// Close 停止后台清理，可重复调用。
func (r *Locker) Close() {
	r.closeOnce.Do(func() {
		close(r.stopCh)
	})
}
