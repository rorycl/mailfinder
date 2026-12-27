package main

import (
	"fmt"
	"strings"
)

// matchCount reports if an email matches the search criteria provided
// (regexes and matchers) by checking that there is at least one count
// for each  counts the numer of hits for a regexp or matcher. This
// should not be used in a concurrent context.
type matchCount struct {
	matchMap map[string]int
	need     int
	got      int
}

// newMatchCount returns a new *matchCount or error if the needed
// number of matches is less than 1. "need" should equal the combined
// length of finder.matchers and finder.searchers.
func newMatchCount(need int) (*matchCount, error) {
	if need < 1 {
		return nil, fmt.Errorf("matchCount initialised with need %d", need)
	}
	return &matchCount{
		matchMap: map[string]int{},
		need:     need,
	}, nil
}

// found reports if this email has met all matchers and searchers
func (m *matchCount) found() bool {
	return m.got == m.need
}

// search searches the provided content with the finder.matchers string
// expressions and finder.searchers regular expressions. If each
// match/search criteria is met, return true, else false.
//
// Consider in future not using regular expressions whose String()
// exactly matches any string matchers since the latter is faster.
func (m *matchCount) search(content string, f *Finder) bool {
	if m.need == 0 {
		panic("matchCount not initialised before use")
	}
	if m.found() {
		return true
	}

	// search string expressions
	for _, str := range f.matchers {
		if _, ok := m.matchMap[str]; ok {
			continue
		}
		if strings.Contains(content, str) {
			m.matchMap[str]++
			m.got++
			if m.found() {
				return true
			}
		}
	}

	// search regular expressions.
	// Note that regular expressions are recorded in the matchMap with
	// an "r#" prefix to try avoid inadvertent overlaps with string
	// matcher keys.
	for _, r := range f.searchers {
		if _, ok := m.matchMap["r#"+r.String()]; ok {
			continue
		}
		if r.MatchString(content) {
			m.matchMap["r#"+r.String()]++
			m.got++
			if m.found() {
				return true
			}
		}
	}
	return m.found()
}
