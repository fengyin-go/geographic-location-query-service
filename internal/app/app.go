// Package app 负责依赖装配。
package app

import (
	"net/http"

	"geolocation/internal/config"
	"geolocation/internal/handler"
	"geolocation/internal/service"
	"geolocation/internal/store"
	"geolocation/pkg/logger"
)

// App 组装完成的应用。
type App struct {
	server *handler.Server
	svc    *service.Service
}

// New 装配 store -> service -> handler。
func New(cfg *config.Config, log *logger.Logger) (*App, error) {
	st := store.NewMemoryStore()
	svc := service.New(st, log, cfg)
	server := handler.NewServer(svc, log, cfg)
	log.Infof("应用装配完成，配置：%s", cfg.String())
	return &App{server: server, svc: svc}, nil
}

// Routes 返回 HTTP 路由。
func (a *App) Routes() http.Handler { return a.server.Routes() }

// Close 停止后台任务（如最近地点查询的残留重试），等待其退出。
// 应在服务关闭流程中调用。
func (a *App) Close() {
	if a.svc != nil {
		a.svc.Close()
	}
}
