package stats

import "github.com/himuhuan/nmc-log-inspector/internal/parser"

// Stats is an immutable snapshot of accumulated log statistics.
type Stats struct {
	Total     int64
	Parsed    int64
	Malformed int64
}

// Accumulator incrementally builds Stats.
type Accumulator struct {
	stats Stats
}

// Add records one successfully parsed entry.
func (a *Accumulator) Add(parser.Entry) {
	a.stats.Total++
	a.stats.Parsed++
}

// AddMalformed records one malformed source line.
func (a *Accumulator) AddMalformed() {
	a.stats.Total++
	a.stats.Malformed++
}

// Snapshot returns the current statistics.
func (a *Accumulator) Snapshot() Stats {
	return a.stats
}
