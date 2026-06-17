package filter

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

// ByPathContains keeps entries whose path contains substr.
func ByPathContains(substr string) Predicate {
	if substr == "" {
		return func(parser.Entry) bool { return true }
	}
	return func(entry parser.Entry) bool {
		return strings.Contains(entry.Path, substr)
	}
}

// ByPathRegex keeps entries whose path matches pattern.
func ByPathRegex(pattern string) (Predicate, error) {
	if pattern == "" {
		return func(parser.Entry) bool { return true }, nil
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("compile path regex %q: %w", pattern, err)
	}
	return func(entry parser.Entry) bool {
		return compiled.MatchString(entry.Path)
	}, nil
}
