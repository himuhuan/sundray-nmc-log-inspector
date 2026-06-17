package filter

import (
	"testing"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

func TestByTime(t *testing.T) {
	base := time.Date(2026, 6, 5, 17, 0, 0, 0, time.UTC)
	from := base
	until := base.Add(time.Hour)

	predicate := ByTime(&from, &until)
	for _, entryTime := range []time.Time{from, from.Add(30 * time.Minute), until} {
		if !predicate(parser.Entry{Time: entryTime}) {
			t.Fatalf("ByTime rejected in-range time %v", entryTime)
		}
	}
	if predicate(parser.Entry{Time: from.Add(-time.Nanosecond)}) {
		t.Fatalf("ByTime accepted before lower bound")
	}
	if predicate(parser.Entry{Time: until.Add(time.Nanosecond)}) {
		t.Fatalf("ByTime accepted after upper bound")
	}

	if !ByTime(&from, nil)(parser.Entry{Time: until}) {
		t.Fatalf("ByTime with only from rejected later time")
	}
	if !ByTime(nil, &until)(parser.Entry{Time: from}) {
		t.Fatalf("ByTime with only until rejected earlier time")
	}
}

func TestParseTimeBoundary(t *testing.T) {
	oldLocal := time.Local
	time.Local = time.FixedZone("LOCAL", 8*60*60)
	defer func() { time.Local = oldLocal }()

	local, err := ParseTimeBoundary("2026-06-05 17:00:00")
	if err != nil {
		t.Fatalf("ParseTimeBoundary() error = %v", err)
	}
	wantLocal := time.Date(2026, 6, 5, 17, 0, 0, 0, time.Local)
	if !local.Equal(wantLocal) {
		t.Fatalf("local boundary = %v, want %v", local, wantLocal)
	}

	explicit, err := ParseTimeBoundary("2026-06-05 17:00:00 +0000")
	if err != nil {
		t.Fatalf("ParseTimeBoundary() explicit error = %v", err)
	}
	if !explicit.Equal(time.Date(2026, 6, 5, 17, 0, 0, 0, time.UTC)) {
		t.Fatalf("explicit boundary = %v, want UTC instant", explicit)
	}
}

func TestByStatus(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		status int
		want   bool
	}{
		{name: "精确状态码", values: []string{"500"}, status: 500, want: true},
		{name: "精确状态码不匹配", values: []string{"500"}, status: 404, want: false},
		{name: "状态类别", values: []string{"5xx"}, status: 503, want: true},
		{name: "多状态值取并集", values: []string{"404,5xx"}, status: 404, want: true},
		{name: "多状态值类别命中", values: []string{"404", "5xx"}, status: 502, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			predicate, err := ByStatus(tt.values...)
			if err != nil {
				t.Fatalf("ByStatus() error = %v", err)
			}
			if got := predicate(parser.Entry{Status: tt.status}); got != tt.want {
				t.Fatalf("predicate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestByMethod(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		method string
		want   bool
	}{
		{name: "大小写不敏感匹配", values: []string{"get"}, method: "GET", want: true},
		{name: "方法集合", values: []string{"GET,POST"}, method: "POST", want: true},
		{name: "方法集合不匹配", values: []string{"GET,POST"}, method: "DELETE", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ByMethod(tt.values...)(parser.Entry{Method: tt.method}); got != tt.want {
				t.Fatalf("predicate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestByPath(t *testing.T) {
	if !ByPathContains("/api")(parser.Entry{Path: "/api/v1/login"}) {
		t.Fatalf("ByPathContains rejected matching path")
	}

	regex, err := ByPathRegex(`^/api/v[0-9]+/`)
	if err != nil {
		t.Fatalf("ByPathRegex() error = %v", err)
	}
	if !regex(parser.Entry{Path: "/api/v2/users"}) {
		t.Fatalf("ByPathRegex rejected matching path")
	}

	combined := And(ByPathContains("/api"), mustPathRegex(t, `login$`))
	if !combined(parser.Entry{Path: "/api/v1/login"}) {
		t.Fatalf("combined path predicate rejected matching path")
	}
	if combined(parser.Entry{Path: "/api/v1/users"}) {
		t.Fatalf("combined path predicate accepted regex mismatch")
	}

	if _, err := ByPathRegex("["); err == nil {
		t.Fatalf("ByPathRegex() error = nil, want non-nil")
	}
}

func TestAnd(t *testing.T) {
	entry := parser.Entry{
		Time:   time.Date(2026, 6, 5, 17, 30, 0, 0, time.UTC),
		Status: 503,
		Path:   "/api/v1/login",
	}
	from := entry.Time.Add(-time.Minute)
	until := entry.Time.Add(time.Minute)
	status, err := ByStatus("5xx")
	if err != nil {
		t.Fatalf("ByStatus() error = %v", err)
	}

	if !And(ByTime(&from, &until), status, ByPathContains("/api"))(entry) {
		t.Fatalf("AND predicate rejected entry satisfying all dimensions")
	}
	if And(ByTime(&from, &until), status, ByPathContains("/admin"))(entry) {
		t.Fatalf("AND predicate accepted entry failing one dimension")
	}
	if !And()(entry) {
		t.Fatalf("empty AND rejected entry")
	}
}

func mustPathRegex(t *testing.T, pattern string) Predicate {
	t.Helper()
	predicate, err := ByPathRegex(pattern)
	if err != nil {
		t.Fatalf("ByPathRegex() error = %v", err)
	}
	return predicate
}
