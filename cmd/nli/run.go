package main

import (
	"fmt"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
	"github.com/himuhuan/nmc-log-inspector/internal/source"
	"github.com/spf13/cobra"
)

func runPipeline(cmd *cobra.Command, inputs []string, cfg runConfig) error {
	return source.Read(cmd.Context(), inputs, source.Options{Concurrency: cfg.concurrency}, func(line source.Line) error {
		entry, err := parser.Parse(line.Text)
		if err != nil {
			if cfg.showMalformed {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s:%d: %v\n", line.File, line.No, err)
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
