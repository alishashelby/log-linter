package checkers

import (
	"regexp"
	"strings"
)

func IsSensitive(s string, keywords []string) bool {
	lower := strings.ToLower(s)
	for _, kw := range keywords {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(kw) + `\b`)
		if re.MatchString(lower) {
			return true
		}
	}

	return false
}
