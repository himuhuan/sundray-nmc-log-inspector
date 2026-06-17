package stats

import (
	"sort"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

// Stats is an immutable snapshot of accumulated log statistics.
type Stats struct {
	Total          int64
	Parsed         int64
	Malformed      int64
	StatusClasses  map[string]int64
	PathCounts     map[string]int64
	IPCounts       map[string]int64
	Bytes          int64
	BodyCount      int64
	AvgBytes       float64
	ErrorRate      float64
	TimeMin        time.Time
	TimeMax        time.Time
	BucketSize     time.Duration
	Buckets        map[int64]int64
	timeCounts     map[int64]int64
	bucketOverride time.Duration
}

// Item is one ranked count entry.
type Item struct {
	Key   string
	Count int64
}

// Accumulator incrementally builds Stats.
type Accumulator struct {
	stats      Stats
	bucketSize time.Duration
	timeCounts map[int64]int64
}

// Options controls Accumulator behavior.
type Options struct {
	BucketSize time.Duration
}

// NewAccumulator creates an Accumulator with options.
func NewAccumulator(opt Options) *Accumulator {
	return &Accumulator{bucketSize: opt.BucketSize}
}

// Add records one successfully parsed entry.
func (a *Accumulator) Add(entry parser.Entry) {
	a.ensureMaps()
	a.stats.Total++
	a.stats.Parsed++
	if class := statusClass(entry.Status); class != "" {
		a.stats.StatusClasses[class]++
	}
	a.stats.PathCounts[entry.Path]++
	a.stats.IPCounts[entry.RemoteHost]++
	if entry.HasBody {
		a.stats.Bytes += entry.Bytes
		a.stats.BodyCount++
	}
	a.addTime(entry.Time)
}

// AddMalformed records one malformed source line.
func (a *Accumulator) AddMalformed() {
	a.stats.Total++
	a.stats.Malformed++
}

// Snapshot returns the current statistics.
func (a *Accumulator) Snapshot() Stats {
	snapshot := a.stats
	snapshot.StatusClasses = cloneCounts(a.stats.StatusClasses)
	snapshot.PathCounts = cloneCounts(a.stats.PathCounts)
	snapshot.IPCounts = cloneCounts(a.stats.IPCounts)
	if len(a.timeCounts) > 0 {
		snapshot.timeCounts = cloneCounts(a.timeCounts)
	} else {
		snapshot.timeCounts = make(map[int64]int64)
	}
	snapshot.bucketOverride = a.bucketSize
	return finalize(snapshot, a.bucketSize)
}

// TopPaths returns the most frequent paths.
func (s Stats) TopPaths(n int) []Item {
	return topN(s.PathCounts, n)
}

// TopIPs returns the most frequent remote hosts.
func (s Stats) TopIPs(n int) []Item {
	return topN(s.IPCounts, n)
}

// Merge combines partial statistics into a single Stats value.
func Merge(parts ...Stats) Stats {
	var merged Stats
	for _, part := range parts {
		merged.Total += part.Total
		merged.Parsed += part.Parsed
		merged.Malformed += part.Malformed
		merged.Bytes += part.Bytes
		merged.BodyCount += part.BodyCount

		mergeCounts(&merged.StatusClasses, part.StatusClasses)
		mergeCounts(&merged.PathCounts, part.PathCounts)
		mergeCounts(&merged.IPCounts, part.IPCounts)
		mergeCounts(&merged.timeCounts, part.timeCounts)

		if part.Parsed > 0 {
			if merged.TimeMin.IsZero() || part.TimeMin.Before(merged.TimeMin) {
				merged.TimeMin = part.TimeMin
			}
			if merged.TimeMax.IsZero() || part.TimeMax.After(merged.TimeMax) {
				merged.TimeMax = part.TimeMax
			}
		}
	}
	return finalize(merged, commonBucketSize(parts))
}

func (a *Accumulator) ensureMaps() {
	if a.stats.StatusClasses == nil {
		a.stats.StatusClasses = make(map[string]int64)
	}
	if a.stats.PathCounts == nil {
		a.stats.PathCounts = make(map[string]int64)
	}
	if a.stats.IPCounts == nil {
		a.stats.IPCounts = make(map[string]int64)
	}
	if a.timeCounts == nil {
		a.timeCounts = make(map[int64]int64)
	}
}

func (a *Accumulator) addTime(t time.Time) {
	if a.stats.Parsed == 1 {
		a.stats.TimeMin = t
		a.stats.TimeMax = t
	} else {
		if t.Before(a.stats.TimeMin) {
			a.stats.TimeMin = t
		}
		if t.After(a.stats.TimeMax) {
			a.stats.TimeMax = t
		}
	}
	a.timeCounts[t.UnixNano()]++
}

func statusClass(status int) string {
	if status < 100 || status > 599 {
		return ""
	}
	return string(rune('0'+status/100)) + "xx"
}

func cloneCounts[K comparable](in map[K]int64) map[K]int64 {
	out := make(map[K]int64, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func mergeCounts[K comparable](dst *map[K]int64, src map[K]int64) {
	if len(src) == 0 {
		return
	}
	if *dst == nil {
		*dst = make(map[K]int64, len(src))
	}
	for key, value := range src {
		(*dst)[key] += value
	}
}

func finalize(s Stats, bucketSize time.Duration) Stats {
	s.StatusClasses = cloneCounts(s.StatusClasses)
	s.PathCounts = cloneCounts(s.PathCounts)
	s.IPCounts = cloneCounts(s.IPCounts)
	s.timeCounts = cloneCounts(s.timeCounts)
	if bucketSize > 0 {
		s.bucketOverride = bucketSize
	}
	if s.Parsed > 0 {
		s.ErrorRate = float64(s.StatusClasses["4xx"]+s.StatusClasses["5xx"]) / float64(s.Parsed)
	}
	if s.BodyCount > 0 {
		s.AvgBytes = float64(s.Bytes) / float64(s.BodyCount)
	}
	if len(s.timeCounts) > 0 {
		s.BucketSize = bucketSize
		if s.BucketSize <= 0 {
			s.BucketSize = chooseBucketSize(s.TimeMax.Sub(s.TimeMin))
		}
		s.Buckets = buildBuckets(s.timeCounts, s.BucketSize)
	} else {
		s.Buckets = make(map[int64]int64)
	}
	return s
}

func commonBucketSize(parts []Stats) time.Duration {
	var common time.Duration
	for _, part := range parts {
		if part.bucketOverride <= 0 {
			continue
		}
		if common == 0 {
			common = part.bucketOverride
			continue
		}
		if common != part.bucketOverride {
			return 0
		}
	}
	return common
}

func topN(counts map[string]int64, n int) []Item {
	if n <= 0 || len(counts) == 0 {
		return nil
	}
	items := make([]Item, 0, len(counts))
	for key, count := range counts {
		items = append(items, Item{Key: key, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Key < items[j].Key
	})
	if n > len(items) {
		n = len(items)
	}
	return items[:n]
}

func buildBuckets(timeCounts map[int64]int64, size time.Duration) map[int64]int64 {
	buckets := make(map[int64]int64)
	if len(timeCounts) == 0 {
		return buckets
	}
	for unixNano, count := range timeCounts {
		start := time.Unix(0, unixNano).Truncate(size).Unix()
		buckets[start] += count
	}
	return buckets
}

func chooseBucketSize(span time.Duration) time.Duration {
	if span <= 0 {
		return time.Second
	}
	for _, step := range bucketSteps {
		if span/step <= 48 {
			return step
		}
	}
	return bucketSteps[len(bucketSteps)-1]
}

var bucketSteps = []time.Duration{
	time.Second,
	5 * time.Second,
	10 * time.Second,
	30 * time.Second,
	time.Minute,
	5 * time.Minute,
	10 * time.Minute,
	30 * time.Minute,
	time.Hour,
	3 * time.Hour,
	6 * time.Hour,
	12 * time.Hour,
	24 * time.Hour,
	7 * 24 * time.Hour,
}
