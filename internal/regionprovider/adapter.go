package regionprovider

import (
	"errors"
	"fmt"
)

type TemporaryError struct{ Message string }

func (e *TemporaryError) Error() string { return e.Message }

type Adapter struct{ Calls int }

func (a *Adapter) Fetch() (string, error) {
	a.Calls++
	if a.Calls == 1 {
		return "", &TemporaryError{Message: "region provider warming up"}
	}
	return "east-district", nil
}

func Normalize(err error) error  { return fmt.Errorf("provider failed: %v", err) }
func IsTemporary(err error) bool { var target *TemporaryError; return errors.As(err, &target) }
