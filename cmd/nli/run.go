package main

import (
	"errors"
	"fmt"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
	"github.com/himuhuan/nmc-log-inspector/internal/source"
	"github.com/spf13/cobra"
)

func runPipeline(cmd *cobra.Command, inputs []string, cfg runConfig) error {
	return source.Read(cmd.Context(), inputs, source.Options{Concurrency: cfg.concurrency}, func(line source.Line) error {
		entry, err := parser.Parse(line.Text)
		if err != nil {
			message := fmt.Sprintf("%s:%d: %v", line.File, line.No, err)
			if cfg.showMalformed {
				fmt.Fprintln(cmd.ErrOrStderr(), message)
			}
			if cfg.strict {
				return strictError{err: errors.New(message)}
			}
			return nil
		}
		if !cfg.predicate(entry) {
			return nil
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), line.Text)
		return err
	})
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
