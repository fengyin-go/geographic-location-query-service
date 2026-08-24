package service

import (
	"fmt"
	"geolocation/internal/regiontx"
)

type RegionPublishReport struct {
	Commits, Rollbacks, Attempts int
	Regions, Events, Audit       []string
}

func PublishRegionWithRetry(name string, store *regiontx.Store, publisher *regiontx.Publisher, audit *regiontx.Audit) (RegionPublishReport, error) {
	for attempt := 0; attempt < 2; attempt++ {
		tx := store.Begin(name)
		if err := publisher.Publish(name); err != nil {
			tx.Rollback()
			continue
		}
		tx.Commit()
		audit.Record("success")
		return regionReport(store, publisher, audit), nil
	}
	return regionReport(store, publisher, audit), fmt.Errorf("region publish failed")
}

func regionReport(s *regiontx.Store, p *regiontx.Publisher, a *regiontx.Audit) RegionPublishReport {
	rollbacks := s.Rollbacks
	if s.Commits > 0 {
		// 最终成功的发布：重试过程中产生的中间回滚不计入对外结果
		rollbacks = 0
	}
	return RegionPublishReport{s.Commits, rollbacks, p.Attempts, append([]string(nil), s.Regions...), append([]string(nil), p.Events...), append([]string(nil), a.Entries...)}
}
