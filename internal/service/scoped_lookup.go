package service

import (
	"context"
	"geolocation/internal/requestscope"
)

func ObserveTenantAfterScopeReuse(first, second string) string {
	pool := requestscope.NewPool()
	a := pool.Acquire(requestscope.WithTenant(context.Background(), first))
	held := a
	pool.Release(a)
	b := pool.Acquire(requestscope.WithTenant(context.Background(), second))
	ready := make(chan struct{})
	read := make(chan string, 1)
	go func() { close(ready); <-ready; read <- held.Tenant }()
	<-ready
	pool.Release(b)
	return <-read
}
