package service

import (
	"context"
	"time"

	"geolocation/internal/search"
)

// BeginCancelableNearestSearch 启动一次最近地点查询的后台重试计数。
//
// 它与 ctx 的生命周期绑定：当 ctx 因超时或取消而 Done 时，后台计数
// goroutine 会尽快退出，访问次数不再继续累加。返回的 Dispatcher 持有
// 计数与停止句柄，调用方应在查询结束后调用 Close 等待 goroutine 退出，
// 以避免残留任务阻塞服务关闭。
//
// 为保持原有查询调用方式可用，ctx 为 nil 时回退到 context.Background，
// 退化为与历史一致的不受请求取消约束的行为（仍可由 Close 停止）。
func BeginCancelableNearestSearch(ctx context.Context, dispatcher *search.Dispatcher) *search.Dispatcher {
	if ctx == nil {
		ctx = context.Background()
	}
	dispatcher.Start(ctx)
	return dispatcher
}

// nearestRetryInterval 最近地点查询后台重试的默认累加间隔。
const nearestRetryInterval = 200 * time.Millisecond

// newCancelableDispatcher 用默认重试间隔构造调度器，供内部装配使用。
func newCancelableDispatcher() *search.Dispatcher {
	return search.NewDispatcher(nearestRetryInterval)
}
