package filter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

// ByStatus keeps entries whose status matches any exact code or class token.
func ByStatus(values ...string) (Predicate, error) {
	exact := make(map[int]struct{})
	classes := make(map[int]struct{})

	for _, value := range values {
		for _, token := range splitList(value) {
			if strings.HasSuffix(token, "xx") && len(token) == 3 {
				class, err := parseStatusClass(token)
				if err != nil {
					return nil, err
				}
				classes[class] = struct{}{}
				continue
			}
			status, err := parseExactStatus(token)
			if err != nil {
				return nil, err
			}
			exact[status] = struct{}{}
		}
	}

	if len(exact) == 0 && len(classes) == 0 {
		return func(parser.Entry) bool { return true }, nil
	}
	return func(entry parser.Entry) bool {
		if _, ok := exact[entry.Status]; ok {
			return true
		}
		_, ok := classes[entry.Status/100]
		return ok
	}, nil
}

func parseStatusClass(token string) (int, error) {
	if token[0] < '1' || token[0] > '5' {
		return 0, fmt.Errorf("parse status class %q: expected 1xx through 5xx", token)
	}
	return int(token[0] - '0'), nil
}

func parseExactStatus(token string) (int, error) {
	if len(token) != 3 {
		return 0, fmt.Errorf("parse status %q: expected three digits or Nxx", token)
	}
	status, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("parse status %q: %w", token, err)
	}
	if status < 100 || status > 599 {
		return 0, fmt.Errorf("parse status %q: expected 100 through 599", token)
	}
	return status, nil
}

func splitList(values string) []string {
	parts := strings.Split(values, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
