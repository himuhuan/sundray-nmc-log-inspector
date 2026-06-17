package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/stats"
)

func TestRenderTextIncludesSectionsAndZeroBuckets(t *testing.T) {
	var buf bytes.Buffer
	snapshot := sampleStats()

	if err := RenderText(&buf, snapshot, 1); err != nil {
		t.Fatalf("RenderText() error = %v", err)
	}
	out := buf.String()
	for _, want := range []string{"Summary", "Status Classes", "Top Paths", "Top IPs", "Bytes", "Time Distribution"} {
		if !strings.Contains(out, want) {
			t.Fatalf("text report missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "2026-06-05T17:01:00Z: 0") {
		t.Fatalf("text report did not fill zero bucket:\n%s", out)
	}
	if strings.Contains(out, "/b:") {
		t.Fatalf("text report ignored topN=1:\n%s", out)
	}
}

func TestRenderJSONStableSchema(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderJSON(&buf, sampleStats(), 1); err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}

	var doc map[string]any
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, buf.String())
	}
	for _, field := range []string{"counts", "statusClasses", "errorRate", "topPaths", "topIPs", "bytes", "bucketSize", "buckets"} {
		if _, ok := doc[field]; !ok {
			t.Fatalf("json missing field %q: %#v", field, doc)
		}
	}
	topPaths := doc["topPaths"].([]any)
	if len(topPaths) != 1 {
		t.Fatalf("len(topPaths) = %d, want 1", len(topPaths))
	}
}

func TestRenderJSONEmptyStats(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderJSON(&buf, stats.Stats{}, 10); err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}

	var doc struct {
		Counts struct {
			Total int64 `json:"total"`
		} `json:"counts"`
		TopPaths []any            `json:"topPaths"`
		Buckets  []any            `json:"buckets"`
		Classes  map[string]int64 `json:"statusClasses"`
	}
	if err := json.Unmarshal(buf.Bytes(), &doc); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if doc.Counts.Total != 0 || len(doc.TopPaths) != 0 || len(doc.Buckets) != 0 {
		t.Fatalf("empty json = %#v", doc)
	}
	if doc.Classes["5xx"] != 0 {
		t.Fatalf("status classes = %#v", doc.Classes)
	}
}

func TestRenderFormatSelection(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		want    string
		wantErr bool
	}{
		{name: "text default", format: FormatText, want: "Summary"},
		{name: "json", format: FormatJSON, want: `"counts"`},
		{name: "invalid", format: "yaml", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := Render(&buf, sampleStats(), tt.format, 1)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Render() error = nil, want non-nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if !strings.Contains(buf.String(), tt.want) {
				t.Fatalf("Render() output missing %q:\n%s", tt.want, buf.String())
			}
		})
	}
}

func sampleStats() stats.Stats {
	start := time.Date(2026, 6, 5, 17, 0, 0, 0, time.UTC)
	return stats.Stats{
		Total:         4,
		Parsed:        3,
		Malformed:     1,
		StatusClasses: map[string]int64{"2xx": 1, "4xx": 1, "5xx": 1},
		PathCounts:    map[string]int64{"/a": 2, "/b": 1},
		IPCounts:      map[string]int64{"10.0.0.1": 2, "10.0.0.2": 1},
		Bytes:         300,
		BodyCount:     2,
		AvgBytes:      150,
		ErrorRate:     2.0 / 3.0,
		TimeMin:       start,
		TimeMax:       start.Add(2 * time.Minute),
		BucketSize:    time.Minute,
		Buckets: map[int64]int64{
			start.Unix():                      2,
			start.Add(2 * time.Minute).Unix(): 1,
		},
	}
}
