package main

import (
	"bytes"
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
