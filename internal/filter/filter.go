package filter

import "github.com/himuhuan/nmc-log-inspector/internal/parser"

// Predicate decides whether an Entry should be kept.
type Predicate func(parser.Entry) bool

// And combines predicates with logical AND. An empty set accepts every entry.
func And(predicates ...Predicate) Predicate {
	active := make([]Predicate, 0, len(predicates))
	for _, predicate := range predicates {
		if predicate != nil {
			active = append(active, predicate)
		}
	}
	return func(entry parser.Entry) bool {
		for _, predicate := range active {
			if !predicate(entry) {
				return false
			}
		}
		return true
	}
}
