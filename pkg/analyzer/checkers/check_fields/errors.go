package check_fields

import "errors"

var (
	errSlogSensitiveData = errors.New("slog field may contain sensitive data")
	errZapSensitiveData  = errors.New("zap field may contain sensitive data")
)
