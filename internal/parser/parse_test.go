package parser

import (
	"strings"
	"testing"
	"time"
)

func TestParseValidScenarios(t *testing.T) {
	wantTime, err := time.Parse(clfTimeLayout, "05/Jun/2026:17:42:13 +0800")
	if err != nil {
		t.Fatalf("parse want time: %v", err)
	}

	tests := []struct {
		name  string
		line  string
		check func(*testing.T, Entry)
	}{
		{
			name: "完整合法行解析出全部字段",
			line: `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024`,
			check: func(t *testing.T, got Entry) {
				t.Helper()
				if got.RemoteHost != "127.0.0.1" || got.Method != "GET" || got.Path != "/index.html" || got.Proto != "HTTP/1.1" || got.Status != 200 || got.Bytes != 1024 {
					t.Fatalf("unexpected entry: %#v", got)
				}
				if !got.HasBody {
					t.Fatalf("HasBody = false, want true")
				}
			},
		},
		{
			name: "时间按布局含时区解析为绝对时刻",
			line: `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024`,
			check: func(t *testing.T, got Entry) {
				t.Helper()
				if !got.Time.Equal(wantTime) {
					t.Fatalf("Time = %v, want %v", got.Time, wantTime)
				}
				_, offset := got.Time.Zone()
				if offset != 8*60*60 {
					t.Fatalf("zone offset = %d, want +0800", offset)
				}
			},
		},
		{
			name: "请求行切分为方法路径协议三段",
			line: `127.0.0.1 - alice [05/Jun/2026:17:42:13 +0800] "POST /api/v1/login?next=/home HTTP/1.1" 302 512`,
			check: func(t *testing.T, got Entry) {
				t.Helper()
				if got.Method != "POST" || got.Path != "/api/v1/login?next=/home" || got.Proto != "HTTP/1.1" {
					t.Fatalf("request fields = %q %q %q", got.Method, got.Path, got.Proto)
				}
			},
		},
		{
			name: "字节为短横记为零且不计响应体",
			line: `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 -`,
			check: func(t *testing.T, got Entry) {
				t.Helper()
				if got.Bytes != 0 || got.HasBody {
					t.Fatalf("Bytes=%d HasBody=%v, want 0 false", got.Bytes, got.HasBody)
				}
			},
		},
		{
			name: "ident 与 authuser 为短横视为空",
			line: `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024`,
			check: func(t *testing.T, got Entry) {
				t.Helper()
				if got.Ident != "" || got.AuthUser != "" {
					t.Fatalf("Ident=%q AuthUser=%q, want empty", got.Ident, got.AuthUser)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestParseMalformedScenarios(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantErrPart string
	}{
		{
			name:        "字段数量不足",
			line:        `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /"`,
			wantErrPart: "parse request",
		},
		{
			name:        "状态码非三位数字",
			line:        `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 2OO 1024`,
			wantErrPart: "parse status",
		},
		{
			name:        "时间格式非法",
			line:        `127.0.0.1 - - [2026-06-05 17:42:13] "GET /index.html HTTP/1.1" 200 1024`,
			wantErrPart: "parse time",
		},
		{
			name:        "字节字段既非数字也非短横",
			line:        `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 abc`,
			wantErrPart: "parse bytes",
		},
		{
			name:        "空行",
			line:        "",
			wantErrPart: "remote host",
		},
		{
			name:        "纯空白行",
			line:        "   \t  ",
			wantErrPart: "remote host",
		},
		{
			name:        "请求行段数不足",
			line:        `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET" 200 1024`,
			wantErrPart: "parse request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseNoPanic(t, tt.line)
			if err == nil {
				t.Fatalf("Parse() error = nil, want non-nil")
			}
			if !strings.Contains(err.Error(), tt.wantErrPart) {
				t.Fatalf("Parse() error = %v, want containing %q", err, tt.wantErrPart)
			}
		})
	}
}

func TestParseDoesNotPanicForArbitraryBytes(t *testing.T) {
	_, _ = parseNoPanic(t, string([]byte{0xff, 0x00, '[', '"', 0xfe}))
}

func parseNoPanic(t *testing.T, line string) (entry Entry, err error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Parse() panicked: %v", r)
		}
	}()
	return Parse(line)
}
