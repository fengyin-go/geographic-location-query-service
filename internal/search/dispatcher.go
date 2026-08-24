package search

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Dispatcher 周期性累加调用计数，用于模拟最近地点查询的后台重试。
//
// 它与一次可取消的查询绑定：查询上下文取消或显式调用 Close 时，
// 后台计数 goroutine 必须尽快退出，避免取消后仍在累加访问次数。
type Dispatcher struct {
	interval  time.Duration
	calls     atomic.Int64
	stop      chan struct{}
	done      chan struct{}
	once      sync.Once // Close 只关闭一次 stop
	startOnce sync.Once // Start 只启动一个 goroutine
	doneOnce  sync.Once // done 只关闭一次
}

// NewDispatcher 构造一个间隔为 interval 的调度器。
func NewDispatcher(interval time.Duration) *Dispatcher {
	return &Dispatcher{interval: interval, stop: make(chan struct{}), done: make(chan struct{})}
}

// Start 启动后台计数 goroutine，传入的 ctx 取消时会一并停止计数。
// 该方法幂等，重复调用不会启动多个 goroutine；在 Close 之后调用也是安全的。
func (d *Dispatcher) Start(ctx context.Context) {
	d.startOnce.Do(func() {
		go d.loop(ctx)
	})
}

func (d *Dispatcher) loop(ctx context.Context) {
	defer d.doneOnce.Do(func() { close(d.done) })
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			d.calls.Add(1)
		case <-ctx.Done():
			return
		case <-d.stop:
			return
		}
	}
}

// Calls 返回累计的访问次数。
func (d *Dispatcher) Calls() int64 { return d.calls.Load() }

// Done 在后台 goroutine 退出后关闭；即使 Start 从未被调用，Close 也会关闭它。
func (d *Dispatcher) Done() <-chan struct{} { return d.done }

// Close 请求停止后台计数并等待 goroutine 退出。
// 无论是否调用过 Start，都保证很快返回，不会永久阻塞。
func (d *Dispatcher) Close() {
	d.once.Do(func() { close(d.stop) })
	// 若 loop goroutine 已运行，其退出时会关闭 done；若从未运行，
	// 这里兜底关闭一次，保证 Close 不会永久阻塞在 <-d.done 上。
	d.doneOnce.Do(func() { close(d.done) })
	<-d.done
}
