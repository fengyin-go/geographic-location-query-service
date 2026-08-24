package requestscope

import (
	"context"
	"sync"
)

type tenantKey struct{}

func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

type Scope struct {
	Tenant string
	Labels []string
}

type Pool struct{ pool sync.Pool }

func NewPool() *Pool {
	p := &Pool{}
	p.pool.New = func() any { return &Scope{} }
	return p
}

func (p *Pool) Acquire(ctx context.Context) *Scope {
	s := p.pool.Get().(*Scope)
	s.Tenant, _ = ctx.Value(tenantKey{}).(string)
	s.Labels = append(s.Labels, "lookup")
	return s
}

func (p *Pool) Release(s *Scope) { p.pool.Put(s) }

func ForAsync(s *Scope) *Scope { return s }
