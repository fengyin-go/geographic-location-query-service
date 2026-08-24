package service

import (
	"geolocation/internal/config"
	"geolocation/internal/search"
	"geolocation/internal/store"
	"geolocation/pkg/logger"
)

// Service 聚合业务逻辑，依赖 Store 与配置。
type Service struct {
	store      store.Store
	log        *logger.Logger
	cfg        *config.Config
	dispatcher *search.Dispatcher
}

// New 构造服务实例。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{
		store:      st,
		log:        log,
		cfg:        cfg,
		dispatcher: newCancelableDispatcher(),
	}
}

// Dispatcher 返回最近地点查询的后台重试调度器，供需要观察或停止它的调用方使用。
func (s *Service) Dispatcher() *search.Dispatcher { return s.dispatcher }

// Close 停止最近地点查询的后台重试并等待其退出。
// 必须在服务关闭流程中调用，避免残留的计数 goroutine 阻塞退出。
func (s *Service) Close() {
	if s.dispatcher != nil {
		s.dispatcher.Close()
	}
}
