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

// Normalize 包装提供方错误以便统一对外暴露。
// 使用 %w 而非 %v 保留错误链，使 IsTemporary 能通过 errors.As 识别出 *TemporaryError，
// 从而让上层重试逻辑区分“临时错误（可重试）”与“永久错误（直接失败）”。
func Normalize(err error) error  { return fmt.Errorf("provider failed: %w", err) }
func IsTemporary(err error) bool { var target *TemporaryError; return errors.As(err, &target) }
