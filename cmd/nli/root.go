package main

import (
	"fmt"
	"runtime"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/filter"
	"github.com/spf13/cobra"
)

type rootOptions struct {
	from          string
	until         string
	status        []string
	method        []string
	path          string
	pathRegex     string
	format        string
	top           int
	bucket        string
	strict        bool
	showMalformed bool
	concurrency   int
}

type runConfig struct {
	predicate     filter.Predicate
	format        string
	top           int
	bucket        time.Duration
	strict        bool
	showMalformed bool
	concurrency   int
}

type usageError struct {
	err error
}

func (e usageError) Error() string {
	return e.err.Error()
}

func (e usageError) Unwrap() error {
	return e.err
}

func newRootCommand() *cobra.Command {
	opts := rootOptions{
		format:      "text",
		top:         10,
		concurrency: runtime.GOMAXPROCS(0),
	}

	cmd := &cobra.Command{
		Use:           "nli [flags] [files...]",
		Short:         "Inspect Apache Common Log Format access logs",
		Args:          cobra.ArbitraryArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := buildRunConfig(opts); err != nil {
				return usageError{err: err}
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "nli: implementation pending")
			return err
		},
	}
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return usageError{err: err}
	})

	flags := cmd.Flags()
	flags.StringVar(&opts.from, "from", "", "include entries at or after this time")
	flags.StringVar(&opts.until, "until", "", "include entries at or before this time")
	flags.StringArrayVar(&opts.status, "status", nil, "status code or class filter, such as 404 or 5xx")
	flags.StringArrayVar(&opts.method, "method", nil, "HTTP method filter")
	flags.StringVar(&opts.path, "path", "", "path substring filter")
	flags.StringVar(&opts.pathRegex, "path-regex", "", "path regular expression filter")
	flags.StringVar(&opts.format, "format", opts.format, "output format: text or json")
	flags.IntVar(&opts.top, "top", opts.top, "number of top paths and IPs to show")
	flags.StringVar(&opts.bucket, "bucket", "", "time bucket duration")
	flags.BoolVar(&opts.strict, "strict", false, "exit when a malformed line is found")
	flags.BoolVar(&opts.showMalformed, "show-malformed", false, "print malformed line diagnostics to stderr")
	flags.IntVar(&opts.concurrency, "concurrency", opts.concurrency, "maximum number of files to process concurrently")

	return cmd
}

func buildRunConfig(opts rootOptions) (runConfig, error) {
	var predicates []filter.Predicate

	from, err := parseOptionalTime(opts.from)
	if err != nil {
		return runConfig{}, err
	}
	until, err := parseOptionalTime(opts.until)
	if err != nil {
		return runConfig{}, err
	}
	if from != nil || until != nil {
		predicates = append(predicates, filter.ByTime(from, until))
	}

	if len(opts.status) > 0 {
		status, err := filter.ByStatus(opts.status...)
		if err != nil {
			return runConfig{}, err
		}
		predicates = append(predicates, status)
	}
	if len(opts.method) > 0 {
		predicates = append(predicates, filter.ByMethod(opts.method...))
	}
	if opts.path != "" {
		predicates = append(predicates, filter.ByPathContains(opts.path))
	}
	if opts.pathRegex != "" {
		pathRegex, err := filter.ByPathRegex(opts.pathRegex)
		if err != nil {
			return runConfig{}, err
		}
		predicates = append(predicates, pathRegex)
	}

	if opts.format != "text" && opts.format != "json" {
		return runConfig{}, fmt.Errorf("invalid --format %q: expected text or json", opts.format)
	}
	if opts.top < 1 {
		return runConfig{}, fmt.Errorf("invalid --top %d: expected positive integer", opts.top)
	}
	if opts.concurrency < 1 {
		return runConfig{}, fmt.Errorf("invalid --concurrency %d: expected positive integer", opts.concurrency)
	}

	var bucket time.Duration
	if opts.bucket != "" {
		bucket, err = time.ParseDuration(opts.bucket)
		if err != nil {
			return runConfig{}, fmt.Errorf("invalid --bucket %q: %w", opts.bucket, err)
		}
		if bucket <= 0 {
			return runConfig{}, fmt.Errorf("invalid --bucket %q: expected positive duration", opts.bucket)
		}
	}

	return runConfig{
		predicate:     filter.And(predicates...),
		format:        opts.format,
		top:           opts.top,
		bucket:        bucket,
		strict:        opts.strict,
		showMalformed: opts.showMalformed,
		concurrency:   opts.concurrency,
	}, nil
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := filter.ParseTimeBoundary(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
