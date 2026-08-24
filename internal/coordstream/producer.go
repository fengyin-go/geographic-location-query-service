package coordstream

import (
	"context"
	"fmt"
)

func Produce(ctx context.Context, rows []string, failAt int) (<-chan string, <-chan error) {
	data := make(chan string)
	errs := make(chan error)
	go func() {
		for i, row := range rows {
			if i == failAt {
				errs <- fmt.Errorf("coordinate source rejected row %d", i)
				return
			}
			select {
			case data <- row:
			case <-ctx.Done():
				return
			}
		}
		close(data)
	}()
	return data, errs
}
