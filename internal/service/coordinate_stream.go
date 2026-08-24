package service

import (
	"context"

	"geolocation/internal/coordstream"
)

func ConsumeCoordinateStream(ctx context.Context, rows []string, failAt int) ([]string, error) {
	data, _ := coordstream.Produce(ctx, rows, failAt)
	result := make([]string, 0, len(rows))
	for {
		select {
		case row, ok := <-data:
			if !ok {
				return result, nil
			}
			result = append(result, row)
		case <-ctx.Done():
			return result, ctx.Err()
		}
	}
}
