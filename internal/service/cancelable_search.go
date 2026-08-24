package service

import (
	"context"
	"geolocation/internal/search"
)

func BeginCancelableNearestSearch(_ context.Context, dispatcher *search.Dispatcher) {
	dispatcher.Start(context.Background())
}
