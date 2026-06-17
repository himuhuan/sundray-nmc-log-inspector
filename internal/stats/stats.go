package stats

import (
	"sort"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

// Stats is an immutable snapshot of accumulated log statistics.
type Stats struct {
	Total         int64
	Parsed        int64
	Malformed     int64
	StatusClasses map[string]int64
	PathCounts    map[string]int64
	IPCounts      map[string]int64
	Bytes         int64
	BodyCount     int64
	AvgBytes      float64
	ErrorRate     float64
}

// Item is one ranked count entry.
type Item struct {
	Key   string
	Count int64
}

// Accumulator incrementally builds Stats.
type Accumulator struct {
	stats Stats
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
	if snapshot.Parsed > 0 {
		snapshot.ErrorRate = float64(snapshot.StatusClasses["4xx"]+snapshot.StatusClasses["5xx"]) / float64(snapshot.Parsed)
	}
	if snapshot.BodyCount > 0 {
		snapshot.AvgBytes = float64(snapshot.Bytes) / float64(snapshot.BodyCount)
	}
	return snapshot
}

// TopPaths returns the most frequent paths.
func (s Stats) TopPaths(n int) []Item {
	return topN(s.PathCounts, n)
}

// TopIPs returns the most frequent remote hosts.
func (s Stats) TopIPs(n int) []Item {
	return topN(s.IPCounts, n)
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
}

func statusClass(status int) string {
	if status < 100 || status > 599 {
		return ""
	}
	return string(rune('0'+status/100)) + "xx"
}

func cloneCounts(in map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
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
