package main

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
	"github.com/himuhuan/nmc-log-inspector/internal/report"
	"github.com/himuhuan/nmc-log-inspector/internal/source"
	"github.com/himuhuan/nmc-log-inspector/internal/stats"
	"github.com/spf13/cobra"
)

func runPipeline(cmd *cobra.Command, inputs []string, cfg runConfig) error {
	parts, err := collectStats(cmd, inputs, cfg)
	if err != nil {
		return err
	}
	return report.Render(cmd.OutOrStdout(), stats.Merge(parts...), cfg.format, cfg.top)
}

func collectStats(cmd *cobra.Command, inputs []string, cfg runConfig) ([]stats.Stats, error) {
	expanded, err := source.ExpandInputs(inputs)
	if err != nil {
		return nil, err
	}
	if len(expanded) == 1 {
		part, err := processInput(cmd.Context(), cmd, expanded[0], cfg, func(message string) {
			fmt.Fprintln(cmd.ErrOrStderr(), message)
		})
		if err != nil {
			return nil, err
		}
		return []stats.Stats{part}, nil
	}

	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		parts    []stats.Stats
		sem      = make(chan struct{}, cfg.concurrency)
		diagMu   sync.Mutex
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
				setRunError(&mu, &firstErr, fmt.Errorf("start stats worker %s canceled: %w", input, ctx.Err()))
				return
			}

			part, err := processInput(ctx, cmd, input, cfg, func(message string) {
				diagMu.Lock()
				defer diagMu.Unlock()
				fmt.Fprintln(cmd.ErrOrStderr(), message)
			})
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				return
			}
			parts = append(parts, part)
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return parts, nil
}

func processInput(ctx context.Context, cmd *cobra.Command, input string, cfg runConfig, diagnose func(string)) (stats.Stats, error) {
	acc := stats.NewAccumulator(stats.Options{BucketSize: cfg.bucket})
	if err := source.Read(ctx, []string{input}, source.Options{Concurrency: 1}, func(line source.Line) error {
		entry, err := parser.Parse(line.Text)
		if err != nil {
			acc.AddMalformed()
			message := fmt.Sprintf("%s:%d: %v", line.File, line.No, err)
			if cfg.showMalformed {
				diagnose(message)
			}
			if cfg.strict {
				return strictError{err: errors.New(message)}
			}
			return nil
		}
		if !cfg.predicate(entry) {
			return nil
		}
		acc.Add(entry)
		return nil
	}); err != nil {
		return stats.Stats{}, err
	}
	return acc.Snapshot(), nil
}

func setRunError(mu *sync.Mutex, first *error, err error) {
	mu.Lock()
	defer mu.Unlock()
	if *first == nil {
		*first = err
	}
}

type strictError struct {
	err error
}

func (e strictError) Error() string {
	return e.err.Error()
}

func (e strictError) Unwrap() error {
	return e.err
}
