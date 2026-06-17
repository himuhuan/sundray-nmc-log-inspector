package source

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestReadFileLineContextAndOrder(t *testing.T) {
	lines := collectFile(t, "../../testdata/multi/access-a.log", Options{})
	if len(lines) != 2 {
		t.Fatalf("len(lines) = %d, want 2", len(lines))
	}
	for i, line := range lines {
		if line.File != "../../testdata/multi/access-a.log" {
			t.Fatalf("line.File = %q", line.File)
		}
		if line.No != int64(i+1) {
			t.Fatalf("line.No = %d, want %d", line.No, i+1)
		}
	}
	if !strings.Contains(lines[0].Text, "/a ") || !strings.Contains(lines[1].Text, "/shared ") {
		t.Fatalf("lines out of file order: %#v", lines)
	}
}

func TestReadManyLines(t *testing.T) {
	var input strings.Builder
	for i := 0; i < 1000; i++ {
		input.WriteString("line\n")
	}

	var count int
	err := read(context.Background(), "many", strings.NewReader(input.String()), Options{}, func(Line) error {
		count++
		return nil
	})
	if err != nil {
		t.Fatalf("read() error = %v", err)
	}
	if count != 1000 {
		t.Fatalf("count = %d, want 1000", count)
	}
}

func TestReadLongLineReturnsError(t *testing.T) {
	err := ReadFile(context.Background(), "../../testdata/long-line.log", Options{MaxLineBytes: 64}, func(Line) error {
		t.Fatal("yield called for overlong line")
		return nil
	})
	if err == nil {
		t.Fatalf("ReadFile() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "long-line.log") || !strings.Contains(err.Error(), "scan") {
		t.Fatalf("ReadFile() error = %v, want scan error with file name", err)
	}
}

func TestReadInputs(t *testing.T) {
	tests := []struct {
		name      string
		inputs    []string
		stdin     string
		wantCount int
	}{
		{
			name:      "多个文件路径",
			inputs:    []string{"../../testdata/multi/access-a.log", "../../testdata/multi/access-b.log"},
			wantCount: 4,
		},
		{
			name:      "glob 模式展开",
			inputs:    []string{filepath.Join("..", "..", "testdata", "multi", "access-*.log")},
			wantCount: 4,
		},
		{
			name:      "无参读取 stdin",
			stdin:     "a\nb\n",
			wantCount: 2,
		},
		{
			name:      "短横读取 stdin",
			inputs:    []string{"-"},
			stdin:     "a\nb\nc\n",
			wantCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var lines []Line
			err := Read(context.Background(), tt.inputs, Options{Stdin: strings.NewReader(tt.stdin), Concurrency: 2}, func(line Line) error {
				lines = append(lines, line)
				return nil
			})
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			if len(lines) != tt.wantCount {
				t.Fatalf("len(lines) = %d, want %d", len(lines), tt.wantCount)
			}
		})
	}
}

func TestReadGzip(t *testing.T) {
	lines := collectFile(t, "../../testdata/access.log.gz", Options{})
	if len(lines) != 5 {
		t.Fatalf("len(lines) = %d, want 5", len(lines))
	}
	if !strings.Contains(lines[0].Text, "/index.html") {
		t.Fatalf("first gzip line = %q", lines[0].Text)
	}
}

func TestReadCorruptGzipReturnsError(t *testing.T) {
	err := ReadFile(context.Background(), "../../testdata/corrupt.log.gz", Options{}, func(Line) error {
		t.Fatal("yield called for corrupt gzip")
		return nil
	})
	if err == nil {
		t.Fatalf("ReadFile() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "open gzip") || !strings.Contains(err.Error(), "corrupt.log.gz") {
		t.Fatalf("ReadFile() error = %v, want gzip file context", err)
	}
}

func TestReadCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Read(ctx, nil, Options{Stdin: strings.NewReader("line\n")}, func(Line) error {
		t.Fatal("yield called after cancellation")
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Read() error = %v, want context.Canceled", err)
	}
}

func TestReadMissingFileReturnsError(t *testing.T) {
	err := ReadFile(context.Background(), "../../testdata/does-not-exist.log", Options{}, func(Line) error {
		t.Fatal("yield called for missing file")
		return nil
	})
	if err == nil {
		t.Fatalf("ReadFile() error = nil, want non-nil")
	}
	if !strings.Contains(err.Error(), "does-not-exist.log") {
		t.Fatalf("ReadFile() error = %v, want file name", err)
	}
}

func TestReadMultipleFilesConsumesAllLines(t *testing.T) {
	lines := collectRead(t, []string{"../../testdata/multi/access-a.log", "../../testdata/multi/access-b.log"}, Options{Concurrency: 2})
	var texts []string
	for _, line := range lines {
		texts = append(texts, line.Text)
	}
	sort.Strings(texts)
	if len(texts) != 4 {
		t.Fatalf("len(texts) = %d, want 4", len(texts))
	}
	if !strings.Contains(strings.Join(texts, "\n"), "/shared") {
		t.Fatalf("texts missing shared path: %#v", texts)
	}
}

func TestWorkerLimit(t *testing.T) {
	tests := []struct {
		name       string
		total      int
		configured int
		want       int
	}{
		{name: "configured cap", total: 5, configured: 2, want: 2},
		{name: "not above files", total: 2, configured: 10, want: 2},
		{name: "minimum one", total: 3, configured: -1, want: workerLimit(3, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := workerLimit(tt.total, tt.configured)
			if got != tt.want {
				t.Fatalf("workerLimit() = %d, want %d", got, tt.want)
			}
			if got > tt.total {
				t.Fatalf("workerLimit() = %d exceeds total %d", got, tt.total)
			}
			if got < 1 {
				t.Fatalf("workerLimit() = %d, want at least 1", got)
			}
		})
	}
}

func collectFile(t *testing.T, path string, opt Options) []Line {
	t.Helper()
	var lines []Line
	err := ReadFile(context.Background(), path, opt, func(line Line) error {
		lines = append(lines, line)
		return nil
	})
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	return lines
}

func collectRead(t *testing.T, inputs []string, opt Options) []Line {
	t.Helper()
	var lines []Line
	err := Read(context.Background(), inputs, opt, func(line Line) error {
		lines = append(lines, line)
		return nil
	})
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	return lines
}
