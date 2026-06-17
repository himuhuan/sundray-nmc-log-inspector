package source

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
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
	Stdin        io.Reader
}

// Read reads all inputs sequentially and calls yield for each line.
func Read(ctx context.Context, inputs []string, opt Options, yield func(Line) error) error {
	expanded, err := expandInputs(inputs)
	if err != nil {
		return err
	}
	for _, input := range expanded {
		if input == "-" {
			stdin := opt.Stdin
			if stdin == nil {
				stdin = os.Stdin
			}
			if err := read(ctx, "-", stdin, opt, yield); err != nil {
				return err
			}
			continue
		}
		if err := ReadFile(ctx, input, opt, yield); err != nil {
			return err
		}
	}
	return nil
}

// ReadFile reads one file sequentially and calls yield for each line.
func ReadFile(ctx context.Context, path string, opt Options, yield func(Line) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	var reader io.Reader = file
	if strings.HasSuffix(path, ".gz") {
		gzipReader, err := gzip.NewReader(file)
		if err != nil {
			return fmt.Errorf("open gzip %s: %w", path, err)
		}
		defer gzipReader.Close()
		reader = gzipReader
	}

	return read(ctx, path, reader, opt, yield)
}

func expandInputs(inputs []string) ([]string, error) {
	if len(inputs) == 0 {
		return []string{"-"}, nil
	}

	var expanded []string
	for _, input := range inputs {
		if input == "-" {
			expanded = append(expanded, input)
			continue
		}
		if hasGlobMeta(input) {
			matches, err := filepath.Glob(input)
			if err != nil {
				return nil, fmt.Errorf("expand glob %s: %w", input, err)
			}
			if len(matches) > 0 {
				expanded = append(expanded, matches...)
				continue
			}
		}
		expanded = append(expanded, input)
	}
	return expanded, nil
}

func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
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
