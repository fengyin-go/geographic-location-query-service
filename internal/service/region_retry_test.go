package service

import (
	"reflect"
	"testing"
	"geolocation/internal/regionprovider"
)

func TestTemporaryRegionFailureRetriesWithoutFallbackWrite(t *testing.T) {
	adapter:=&regionprovider.Adapter{}
	store:=&RegionResolutionStore{}
	if err:=ResolveRegionWithRetry(adapter,store); err!=nil { t.Fatalf("temporary region failure was not retried: %v",err) }
	if adapter.Calls!=2 || store.Fallbacks!=0 || !reflect.DeepEqual(store.Values,[]string{"east-district"}) {
		t.Fatalf("region retry left a fallback side effect: calls=%d store=%+v",adapter.Calls,store)
	}
}
