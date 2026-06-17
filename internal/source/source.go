package source

import (
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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
	Concurrency  int
}

// Read reads all inputs and calls yield for each line.
func Read(ctx context.Context, inputs []string, opt Options, yield func(Line) error) error {
	expanded, err := ExpandInputs(inputs)
	if err != nil {
		return err
	}
	if len(expanded) == 1 {
		return readInput(ctx, expanded[0], opt, yield)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg      sync.WaitGroup
		errMu   sync.Mutex
		first   error
		yieldMu sync.Mutex
		sem     = make(chan struct{}, workerLimit(len(expanded), opt.Concurrency))
	)
	for _, input := range expanded {
		input := input
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				setFirstError(&errMu, &first, fmt.Errorf("start reader %s canceled: %w", input, ctx.Err()))
				return
			}

			err := readInput(ctx, input, opt, func(line Line) error {
				yieldMu.Lock()
				defer yieldMu.Unlock()
				return yield(line)
			})
			if err != nil {
				setFirstError(&errMu, &first, err)
				cancel()
			}
		}()
	}
	wg.Wait()
	return first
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

func readInput(ctx context.Context, input string, opt Options, yield func(Line) error) error {
	if input == "-" {
		stdin := opt.Stdin
		if stdin == nil {
			stdin = os.Stdin
		}
		return read(ctx, "-", stdin, opt, yield)
	}
	return ReadFile(ctx, input, opt, yield)
}

// ExpandInputs expands positional inputs into concrete source names.
func ExpandInputs(inputs []string) ([]string, error) {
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

func workerLimit(total int, configured int) int {
	limit := configured
	if limit <= 0 {
		limit = runtime.GOMAXPROCS(0)
	}
	if limit < 1 {
		limit = 1
	}
	if limit > total {
		limit = total
	}
	return limit
}

func setFirstError(mu *sync.Mutex, first *error, err error) {
	mu.Lock()
	defer mu.Unlock()
	if *first == nil {
		*first = err
	}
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
