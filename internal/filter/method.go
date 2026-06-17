package filter

import (
	"strings"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

// ByMethod keeps entries whose HTTP method matches any configured method.
func ByMethod(values ...string) Predicate {
	methods := make(map[string]struct{})
	for _, value := range values {
		for _, token := range splitList(value) {
			methods[strings.ToUpper(token)] = struct{}{}
		}
	}
	if len(methods) == 0 {
		return func(parser.Entry) bool { return true }
	}
	return func(entry parser.Entry) bool {
		_, ok := methods[strings.ToUpper(entry.Method)]
		return ok
	}
}
