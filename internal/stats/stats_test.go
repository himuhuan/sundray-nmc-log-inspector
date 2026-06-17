package stats

import (
	"reflect"
	"testing"
	"time"

	"github.com/himuhuan/nmc-log-inspector/internal/parser"
)

func TestMergeCombinesComponents(t *testing.T) {
	first := snapshotOf(
		entry("10.0.0.1", "/a", 200, 100, true, at(0)),
		entry("10.0.0.2", "/b", 404, 0, false, at(60)),
	)
	secondAcc := Accumulator{}
	secondAcc.Add(entry("10.0.0.1", "/a", 500, 300, true, at(120)))
	secondAcc.AddMalformed()
	second := secondAcc.Snapshot()

	merged := Merge(first, second)
	if merged.Total != 4 || merged.Parsed != 3 || merged.Malformed != 1 {
		t.Fatalf("counts = total:%d parsed:%d malformed:%d", merged.Total, merged.Parsed, merged.Malformed)
	}
	if merged.StatusClasses["2xx"] != 1 || merged.StatusClasses["4xx"] != 1 || merged.StatusClasses["5xx"] != 1 {
		t.Fatalf("status classes = %#v", merged.StatusClasses)
	}
	if merged.PathCounts["/a"] != 2 || merged.IPCounts["10.0.0.1"] != 2 {
		t.Fatalf("path/ip counts = %#v %#v", merged.PathCounts, merged.IPCounts)
	}
	if merged.Bytes != 400 || merged.BodyCount != 2 || merged.AvgBytes != 200 {
		t.Fatalf("bytes stats = bytes:%d body:%d avg:%f", merged.Bytes, merged.BodyCount, merged.AvgBytes)
	}
	if !merged.TimeMin.Equal(at(0)) || !merged.TimeMax.Equal(at(120)) {
		t.Fatalf("time range = %v - %v", merged.TimeMin, merged.TimeMax)
	}
}

func TestMergeOrderIndependent(t *testing.T) {
	parts := []Stats{
		snapshotOf(entry("10.0.0.1", "/b", 500, 100, true, at(30))),
		snapshotOf(entry("10.0.0.2", "/a", 200, 200, true, at(0))),
		snapshotOf(entry("10.0.0.1", "/a", 404, 0, false, at(60))),
	}

	left := Merge(parts[0], parts[1], parts[2])
	right := Merge(parts[2], parts[0], parts[1])
	if !reflect.DeepEqual(left, right) {
		t.Fatalf("Merge order changed result:\nleft=%#v\nright=%#v", left, right)
	}
}

func TestMergeAssociative(t *testing.T) {
	a := snapshotOf(entry("10.0.0.1", "/a", 200, 100, true, at(0)))
	b := snapshotOf(entry("10.0.0.2", "/b", 404, 0, false, at(60)))
	c := snapshotOf(entry("10.0.0.3", "/c", 500, 300, true, at(120)))

	left := Merge(Merge(a, b), c)
	right := Merge(a, Merge(b, c))
	if !reflect.DeepEqual(left, right) {
		t.Fatalf("Merge associativity failed:\nleft=%#v\nright=%#v", left, right)
	}
}

func snapshotOf(entries ...parser.Entry) Stats {
	var acc Accumulator
	for _, entry := range entries {
		acc.Add(entry)
	}
	return acc.Snapshot()
}

func entry(ip, path string, status int, bytes int64, hasBody bool, ts time.Time) parser.Entry {
	return parser.Entry{
		RemoteHost: ip,
		Path:       path,
		Status:     status,
		Bytes:      bytes,
		HasBody:    hasBody,
		Time:       ts,
	}
}

func at(seconds int64) time.Time {
	return time.Unix(1_780_000_000+seconds, 0).UTC()
}
