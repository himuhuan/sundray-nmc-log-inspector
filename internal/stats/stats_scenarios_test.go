package stats

import (
	"reflect"
	"testing"
	"time"
)

func TestAccumulatorCountsAndStatusClasses(t *testing.T) {
	var acc Accumulator
	acc.Add(entry("10.0.0.1", "/ok", 200, 100, true, at(0)))
	acc.Add(entry("10.0.0.2", "/redirect", 301, 100, true, at(1)))
	acc.Add(entry("10.0.0.3", "/missing", 404, 100, true, at(2)))
	acc.Add(entry("10.0.0.4", "/err", 500, 100, true, at(3)))
	acc.AddMalformed()

	got := acc.Snapshot()
	if got.Total != 5 || got.Parsed != 4 || got.Malformed != 1 {
		t.Fatalf("counts = total:%d parsed:%d malformed:%d", got.Total, got.Parsed, got.Malformed)
	}
	wantClasses := map[string]int64{"2xx": 1, "3xx": 1, "4xx": 1, "5xx": 1}
	if !reflect.DeepEqual(got.StatusClasses, wantClasses) {
		t.Fatalf("StatusClasses = %#v, want %#v", got.StatusClasses, wantClasses)
	}
	if got.ErrorRate != 0.5 {
		t.Fatalf("ErrorRate = %f, want 0.5", got.ErrorRate)
	}
}

func TestErrorRateZeroWhenNoParsed(t *testing.T) {
	var acc Accumulator
	acc.AddMalformed()

	got := acc.Snapshot()
	if got.Parsed != 0 || got.ErrorRate != 0 {
		t.Fatalf("Parsed=%d ErrorRate=%f, want 0 and 0", got.Parsed, got.ErrorRate)
	}
}

func TestTopNScenarios(t *testing.T) {
	stats := Stats{
		PathCounts: map[string]int64{"/b": 3, "/a": 3, "/c": 1},
		IPCounts:   map[string]int64{"10.0.0.2": 2, "10.0.0.1": 2},
	}

	if got := stats.TopPaths(2); !reflect.DeepEqual(got, []Item{{Key: "/a", Count: 3}, {Key: "/b", Count: 3}}) {
		t.Fatalf("TopPaths(2) = %#v", got)
	}
	if got := stats.TopPaths(10); len(got) != 3 {
		t.Fatalf("TopPaths(10) length = %d, want all 3", len(got))
	}
	if got := stats.TopIPs(2); !reflect.DeepEqual(got, []Item{{Key: "10.0.0.1", Count: 2}, {Key: "10.0.0.2", Count: 2}}) {
		t.Fatalf("TopIPs(2) = %#v", got)
	}
}

func TestBytesAverage(t *testing.T) {
	var acc Accumulator
	acc.Add(entry("10.0.0.1", "/a", 200, 100, true, at(0)))
	acc.Add(entry("10.0.0.1", "/b", 200, 200, true, at(1)))
	acc.Add(entry("10.0.0.1", "/c", 200, 300, true, at(2)))
	acc.Add(entry("10.0.0.1", "/none", 200, 0, false, at(3)))

	got := acc.Snapshot()
	if got.Bytes != 600 || got.BodyCount != 3 || got.AvgBytes != 200 {
		t.Fatalf("bytes = %d bodyCount = %d avg = %f", got.Bytes, got.BodyCount, got.AvgBytes)
	}
}

func TestBytesAverageZeroWithoutBody(t *testing.T) {
	var acc Accumulator
	acc.Add(entry("10.0.0.1", "/none-a", 200, 0, false, at(0)))
	acc.Add(entry("10.0.0.1", "/none-b", 204, 0, false, at(1)))

	got := acc.Snapshot()
	if got.BodyCount != 0 || got.AvgBytes != 0 {
		t.Fatalf("BodyCount=%d AvgBytes=%f, want zero", got.BodyCount, got.AvgBytes)
	}
}

func TestTimeBuckets(t *testing.T) {
	t.Run("缺省按跨度自动选粒度", func(t *testing.T) {
		var acc Accumulator
		acc.Add(entry("10.0.0.1", "/start", 200, 1, true, time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)))
		acc.Add(entry("10.0.0.1", "/end", 200, 1, true, time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC)))

		got := acc.Snapshot()
		if got.BucketSize != 30*time.Minute {
			t.Fatalf("BucketSize = %v, want 30m", got.BucketSize)
		}
		if len(got.Buckets) != 2 {
			t.Fatalf("len(Buckets) = %d, want non-empty buckets only", len(got.Buckets))
		}
	})

	t.Run("显式 bucket 覆盖", func(t *testing.T) {
		acc := NewAccumulator(Options{BucketSize: 10 * time.Minute})
		acc.Add(entry("10.0.0.1", "/a", 200, 1, true, at(0)))
		acc.Add(entry("10.0.0.1", "/b", 200, 1, true, at(1200)))

		got := acc.Snapshot()
		if got.BucketSize != 10*time.Minute {
			t.Fatalf("BucketSize = %v, want 10m", got.BucketSize)
		}
	})

	t.Run("单一时刻退化为单桶", func(t *testing.T) {
		var acc Accumulator
		acc.Add(entry("10.0.0.1", "/a", 200, 1, true, at(0)))
		acc.Add(entry("10.0.0.1", "/b", 200, 1, true, at(0)))

		got := acc.Snapshot()
		if got.BucketSize != time.Second || len(got.Buckets) != 1 {
			t.Fatalf("BucketSize=%v len(Buckets)=%d, want 1s and 1 bucket", got.BucketSize, len(got.Buckets))
		}
	})
}
