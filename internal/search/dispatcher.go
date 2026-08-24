package search

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type Dispatcher struct {
	interval time.Duration
	calls    atomic.Int64
	stop     chan struct{}
	done     chan struct{}
	once     sync.Once
}

func NewDispatcher(interval time.Duration) *Dispatcher {
	return &Dispatcher{interval: interval, stop: make(chan struct{}), done: make(chan struct{})}
}

func (d *Dispatcher) Start(context.Context) {
	go func() {
		defer close(d.done)
		ticker := time.NewTicker(d.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				d.calls.Add(1)
			case <-d.stop:
				return
			}
		}
	}()
}

func (d *Dispatcher) Calls() int64          { return d.calls.Load() }
func (d *Dispatcher) Done() <-chan struct{} { return d.done }
func (d *Dispatcher) Close()                { d.once.Do(func() { close(d.stop) }); <-d.done }
