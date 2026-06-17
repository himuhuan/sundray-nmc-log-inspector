package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "success", err: nil, want: 0},
		{name: "runtime error", err: errors.New("open failed"), want: 1},
		{name: "usage error", err: usageError{err: errors.New("bad flag")}, want: 2},
		{name: "strict malformed", err: strictError{err: errors.New("malformed")}, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Fatalf("exitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRootCommandExitScenarios(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantErrSub string
	}{
		{
			name:     "成功退出 0",
			args:     []string{"../../testdata/access.log"},
			wantCode: 0,
		},
		{
			name:       "运行期错误退出 1",
			args:       []string{"../../testdata/missing.log"},
			wantCode:   1,
			wantErrSub: "missing.log",
		},
		{
			name:       "用法错误退出 2",
			args:       []string{"--status", "9zz", "../../testdata/access.log"},
			wantCode:   2,
			wantErrSub: "parse status",
		},
		{
			name:       "strict 遇畸形行退出 3",
			args:       []string{"--strict", "../../testdata/malformed.log"},
			wantCode:   3,
			wantErrSub: "parse request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRootCommand()
			var stdout, stderr bytes.Buffer
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			if got := exitCode(err); got != tt.wantCode {
				t.Fatalf("exitCode() = %d, want %d; err=%v", got, tt.wantCode, err)
			}
			if tt.wantErrSub != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErrSub)) {
				t.Fatalf("error = %v, want containing %q", err, tt.wantErrSub)
			}
		})
	}
}

func TestRootCommandDiagnosticsAndConcurrency(t *testing.T) {
	t.Run("show malformed prints diagnostics and continues", func(t *testing.T) {
		stdout, stderr, err := executeRoot("--show-malformed", "../../testdata/malformed.log")
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if !strings.Contains(stderr, "../../testdata/malformed.log:") || !strings.Contains(stderr, "parse") {
			t.Fatalf("stderr missing malformed diagnostics:\n%s", stderr)
		}
		if !strings.Contains(stdout, "Summary") || !strings.Contains(stdout, "malformed: 7") {
			t.Fatalf("stdout missing report/malformed count:\n%s", stdout)
		}
	})

	t.Run("concurrency controls multi file processing", func(t *testing.T) {
		stdout, _, err := executeRoot("--format", "json", "--concurrency", "2", "../../testdata/multi/access-*.log")
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if !strings.Contains(stdout, `"total": 4`) || !strings.Contains(stdout, `"key": "/shared"`) {
			t.Fatalf("stdout missing merged multi-file report:\n%s", stdout)
		}
	})
}

func TestRootCommandIntegratedReports(t *testing.T) {
	t.Run("text report includes malformed top and distribution", func(t *testing.T) {
		stdout, _, err := executeRoot("../../testdata/access.log", "../../testdata/malformed.log")
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		for _, want := range []string{"malformed: 7", "Top Paths", "/api/v1/users: 2", "Time Distribution"} {
			if !strings.Contains(stdout, want) {
				t.Fatalf("text report missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("json report includes malformed top and distribution", func(t *testing.T) {
		stdout, _, err := executeRoot("--format", "json", "../../testdata/access.log", "../../testdata/malformed.log")
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		var doc struct {
			Counts struct {
				Total     int64 `json:"total"`
				Parsed    int64 `json:"parsed"`
				Malformed int64 `json:"malformed"`
			} `json:"counts"`
			TopPaths []struct {
				Key   string `json:"key"`
				Count int64  `json:"count"`
			} `json:"topPaths"`
			Buckets []struct {
				Start string `json:"start"`
				Count int64  `json:"count"`
			} `json:"buckets"`
		}
		if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, stdout)
		}
		if doc.Counts.Total != 12 || doc.Counts.Parsed != 5 || doc.Counts.Malformed != 7 {
			t.Fatalf("counts = %#v", doc.Counts)
		}
		if len(doc.TopPaths) == 0 || doc.TopPaths[0].Key != "/api/v1/users" || doc.TopPaths[0].Count != 2 {
			t.Fatalf("topPaths = %#v", doc.TopPaths)
		}
		if len(doc.Buckets) == 0 {
			t.Fatalf("buckets empty")
		}
	})
}

func executeRoot(args ...string) (string, string, error) {
	cmd := newRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return stdout.String(), stderr.String(), err
}
