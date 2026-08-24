package service

import (
	"context"
	"geolocation/internal/search"
	"testing"
	"time"
)

func TestCanceledNearestSearchStopsRetriesAndShutsDown(t *testing.T) {
	dispatcher := search.NewDispatcher(time.Millisecond)
	defer dispatcher.Close()
	ctx, cancel := context.WithCancel(context.Background())
	BeginCancelableNearestSearch(ctx, dispatcher)
	deadline := time.After(100 * time.Millisecond)
	for dispatcher.Calls() == 0 {
		select {
		case <-deadline:
			t.Fatal("nearest search never reached the provider")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	cancel()
	select {
	case <-dispatcher.Done():
	case <-time.After(80 * time.Millisecond):
		t.Fatalf("nearest search kept retrying after cancellation; calls=%d", dispatcher.Calls())
	}
	before := dispatcher.Calls()
	time.Sleep(5 * time.Millisecond)
	if after := dispatcher.Calls(); after != before {
		t.Fatalf("provider calls grew after cancellation: before=%d after=%d", before, after)
	}
}

var nearestPlacesSignature func(*Service, float64, float64, int) []PlaceDistance = (*Service).NearestPlaces
