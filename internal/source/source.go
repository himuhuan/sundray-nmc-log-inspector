package source

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
)

const defaultMaxLineBytes = 1024 * 1024

// Line is one source log line with its origin context.
type Line struct {
	File string
	No   int64
	Text string
}

// Options controls source reading behavior.
type Options struct {
	MaxLineBytes int
}

// ReadFile reads one file sequentially and calls yield for each line.
func ReadFile(ctx context.Context, path string, opt Options, yield func(Line) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	return read(ctx, path, file, opt, yield)
}

func read(ctx context.Context, name string, r io.Reader, opt Options, yield func(Line) error) error {
	maxLineBytes := opt.MaxLineBytes
	if maxLineBytes <= 0 {
		maxLineBytes = defaultMaxLineBytes
	}

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxLineBytes)

	var lineNo int64
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("read %s canceled: %w", name, err)
		}
		lineNo++
		if err := yield(Line{File: name, No: lineNo, Text: scanner.Text()}); err != nil {
			return fmt.Errorf("yield %s:%d: %w", name, lineNo, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan %s:%d: %w", name, lineNo+1, err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("read %s canceled: %w", name, err)
	}
	return nil
}
