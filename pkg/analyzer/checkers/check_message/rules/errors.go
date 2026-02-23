package rules

import "errors"

var (
	errInEnglishOnly          = errors.New("log message must be in english only")
	errStartWithLowercaseOnly = errors.New("log message must start with a lowercase letter")
	errSensitiveData          = errors.New("log message may contain sensitive data")
	errNoSpecialSymbols       = errors.New("log message must not contain special characters or emoji")
)
