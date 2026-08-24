package service

import (
	"context"
	"geolocation/internal/geocoder"
)

func ReverseLookup(ctx context.Context, client *geocoder.Client, label string) (string, error) {
	client.Bind(ctx)
	return client.Resolve(context.Background(), label)
}
