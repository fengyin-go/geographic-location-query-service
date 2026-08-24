package service

import (
	"reflect"
	"testing"
	"geolocation/internal/regiontx"
)

func TestRegionPublishRetryKeepsOneCommittedOutcome(t *testing.T) {
	store := &regiontx.Store{}
	publisher := &regiontx.Publisher{Failures:1}
	audit := &regiontx.Audit{}
	report, err := PublishRegionWithRetry("north-zone", store, publisher, audit)
	if err != nil { t.Fatalf("temporary publish failure was not recovered: %v", err) }
	if report.Commits != 1 || report.Rollbacks != 0 || report.Attempts != 2 {
		t.Fatalf("transaction lifecycle changed across publish retry: %+v", report)
	}
	if !reflect.DeepEqual(report.Regions, []string{"north-zone"}) || !reflect.DeepEqual(report.Events, []string{"north-zone"}) || !reflect.DeepEqual(report.Audit, []string{"success"}) {
		t.Fatalf("region outcome was duplicated or published early: %+v", report)
	}
}
