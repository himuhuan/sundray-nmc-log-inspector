package filter

import (
	"fmt"
	"strings"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

const (
	boundaryLayout     = "2006-01-02 15:04:05"
	boundaryZoneLayout = "2006-01-02 15:04:05 -0700"
)

// ByTime keeps entries within the closed [from, until] interval.
func ByTime(from, until *time.Time) Predicate {
	var (
		fromValue  time.Time
		untilValue time.Time
		hasFrom    bool
		hasUntil   bool
	)
	if from != nil {
		fromValue = *from
		hasFrom = true
	}
	if until != nil {
		untilValue = *until
		hasUntil = true
	}
	return func(entry parser.Entry) bool {
		if hasFrom && entry.Time.Before(fromValue) {
			return false
		}
		if hasUntil && entry.Time.After(untilValue) {
			return false
		}
		return true
	}
}

// ParseTimeBoundary parses a CLI time boundary.
func ParseTimeBoundary(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, fmt.Errorf("parse time boundary: empty value")
	}

	if t, err := time.Parse(boundaryZoneLayout, value); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	t, err := time.ParseInLocation(boundaryLayout, value, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse time boundary %q: %w", value, err)
	}
	return t, nil
}
