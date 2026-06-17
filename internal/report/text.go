package report

import (
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/stats"
)

// RenderText writes a human-readable report.
func RenderText(w io.Writer, snapshot stats.Stats, topN int) error {
	if topN <= 0 {
		topN = 10
	}
	write := func(format string, args ...any) error {
		_, err := fmt.Fprintf(w, format, args...)
		return err
	}

	if err := write("Summary\n"); err != nil {
		return err
	}
	if err := write("  total: %d\n  parsed: %d\n  malformed: %d\n\n", snapshot.Total, snapshot.Parsed, snapshot.Malformed); err != nil {
		return err
	}

	if err := write("Status Classes\n"); err != nil {
		return err
	}
	for _, class := range []string{"1xx", "2xx", "3xx", "4xx", "5xx"} {
		if err := write("  %s: %d\n", class, snapshot.StatusClasses[class]); err != nil {
			return err
		}
	}
	if err := write("  error_rate: %.4f\n\n", snapshot.ErrorRate); err != nil {
		return err
	}

	if err := writeItems(w, "Top Paths", snapshot.TopPaths(topN)); err != nil {
		return err
	}
	if err := writeItems(w, "Top IPs", snapshot.TopIPs(topN)); err != nil {
		return err
	}

	if err := write("Bytes\n  total: %d\n  body_count: %d\n  average: %.2f\n\n", snapshot.Bytes, snapshot.BodyCount, snapshot.AvgBytes); err != nil {
		return err
	}

	return writeBuckets(w, snapshot)
}

func writeItems(w io.Writer, title string, items []stats.Item) error {
	if _, err := fmt.Fprintf(w, "%s\n", title); err != nil {
		return err
	}
	if len(items) == 0 {
		_, err := fmt.Fprintln(w, "  (none)")
		return err
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(w, "  %s: %d\n", item.Key, item.Count); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}

func writeBuckets(w io.Writer, snapshot stats.Stats) error {
	if _, err := fmt.Fprintln(w, "Time Distribution"); err != nil {
		return err
	}
	if len(snapshot.Buckets) == 0 || snapshot.BucketSize <= 0 || snapshot.TimeMin.IsZero() || snapshot.TimeMax.IsZero() {
		_, err := fmt.Fprintln(w, "  (none)")
		return err
	}

	starts := continuousBucketStarts(snapshot)
	for _, start := range starts {
		count := snapshot.Buckets[start.Unix()]
		if _, err := fmt.Fprintf(w, "  %s: %d\n", start.Format(time.RFC3339), count); err != nil {
			return err
		}
	}
	return nil
}

func continuousBucketStarts(snapshot stats.Stats) []time.Time {
	start := snapshot.TimeMin.Truncate(snapshot.BucketSize)
	end := snapshot.TimeMax.Truncate(snapshot.BucketSize)
	var starts []time.Time
	for t := start; !t.After(end); t = t.Add(snapshot.BucketSize) {
		starts = append(starts, t)
	}
	sort.Slice(starts, func(i, j int) bool {
		return starts[i].Before(starts[j])
	})
	return starts
}
