package report

import (
	"encoding/json"
	"io"
	"sort"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/stats"
)

// RenderJSON writes a machine-readable report.
func RenderJSON(w io.Writer, snapshot stats.Stats, topN int) error {
	if topN <= 0 {
		topN = 10
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(jsonReport{
		Counts: countsReport{
			Total:     snapshot.Total,
			Parsed:    snapshot.Parsed,
			Malformed: snapshot.Malformed,
		},
		StatusClasses: statusClassesReport(snapshot.StatusClasses),
		ErrorRate:     snapshot.ErrorRate,
		TopPaths:      itemsReport(snapshot.TopPaths(topN)),
		TopIPs:        itemsReport(snapshot.TopIPs(topN)),
		Bytes: bytesReport{
			Total:     snapshot.Bytes,
			BodyCount: snapshot.BodyCount,
			Average:   snapshot.AvgBytes,
		},
		BucketSize: snapshot.BucketSize.String(),
		Buckets:    bucketsReport(snapshot),
	})
}

type jsonReport struct {
	Counts        countsReport       `json:"counts"`
	StatusClasses map[string]int64   `json:"statusClasses"`
	ErrorRate     float64            `json:"errorRate"`
	TopPaths      []itemReport       `json:"topPaths"`
	TopIPs        []itemReport       `json:"topIPs"`
	Bytes         bytesReport        `json:"bytes"`
	BucketSize    string             `json:"bucketSize"`
	Buckets       []bucketItemReport `json:"buckets"`
}

type countsReport struct {
	Total     int64 `json:"total"`
	Parsed    int64 `json:"parsed"`
	Malformed int64 `json:"malformed"`
}

type itemReport struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

type bytesReport struct {
	Total     int64   `json:"total"`
	BodyCount int64   `json:"bodyCount"`
	Average   float64 `json:"average"`
}

type bucketItemReport struct {
	Start string `json:"start"`
	Count int64  `json:"count"`
}

func itemsReport(items []stats.Item) []itemReport {
	out := make([]itemReport, 0, len(items))
	for _, item := range items {
		out = append(out, itemReport{Key: item.Key, Count: item.Count})
	}
	return out
}

func statusClassesReport(classes map[string]int64) map[string]int64 {
	out := make(map[string]int64, 5)
	for _, class := range []string{"1xx", "2xx", "3xx", "4xx", "5xx"} {
		out[class] = classes[class]
	}
	return out
}

func bucketsReport(snapshot stats.Stats) []bucketItemReport {
	if len(snapshot.Buckets) == 0 {
		return []bucketItemReport{}
	}
	starts := make([]int64, 0, len(snapshot.Buckets))
	for start := range snapshot.Buckets {
		starts = append(starts, start)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })

	out := make([]bucketItemReport, 0, len(starts))
	for _, start := range starts {
		out = append(out, bucketItemReport{
			Start: time.Unix(start, 0).UTC().Format(time.RFC3339),
			Count: snapshot.Buckets[start],
		})
	}
	return out
}
