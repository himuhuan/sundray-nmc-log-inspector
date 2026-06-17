package main

import (
	"fmt"
	"runtime"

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

func newRootCommand() *cobra.Command {
	opts := rootOptions{
		format:      "text",
		top:         10,
		concurrency: runtime.GOMAXPROCS(0),
	}

	cmd := &cobra.Command{
		Use:   "nli [flags] [files...]",
		Short: "Inspect Apache Common Log Format access logs",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "nli: implementation pending")
			return err
		},
	}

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
