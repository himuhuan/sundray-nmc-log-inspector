package stats

import "github.com/himuhuan/nmc-log-inspector/internal/parser"

// Stats is an immutable snapshot of accumulated log statistics.
type Stats struct {
	Total         int64
	Parsed        int64
	Malformed     int64
	StatusClasses map[string]int64
	ErrorRate     float64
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
	if snapshot.Parsed > 0 {
		snapshot.ErrorRate = float64(snapshot.StatusClasses["4xx"]+snapshot.StatusClasses["5xx"]) / float64(snapshot.Parsed)
	}
	return snapshot
}

func (a *Accumulator) ensureMaps() {
	if a.stats.StatusClasses == nil {
		a.stats.StatusClasses = make(map[string]int64)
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
