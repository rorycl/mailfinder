package sorter

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/rorycl/letters/email"
)

type Summarizer interface {
	Summarize(email *email.Email) (string, error)
}

// dateContents records the datetime and materialized contents of an email.
type dateContents struct {
	dateTime time.Time
	contents string
}

// Sorter is a type to help sort emails time order.
type Sorter struct {
	dateContents []dateContents
	summarizer   Summarizer
}

// NewSorter creates a new Sorter.
func NewSorter(sz Summarizer) (*Sorter, error) {
	return &Sorter{
		dateContents: []dateContents{},
		summarizer:   sz,
	}, nil
}

// Add adds an email entry to the map. Mutex locking is required to ensure that
// additions to the indexMap are concurrent safe. (mailboxoperator concurrently
// processes mbox and maildir mailboxes.) The summarized email only is stored, to avoid
// memory bloat.
func (s *Sorter) Add(e *email.Email) error {
	summary, err := s.summarizer.Summarize(e)
	if err != nil {
		return fmt.Errorf("add error: %w", err)
	}
	s.dateContents = append(s.dateContents, dateContents{e.Headers.Date, summary})
	return nil
}

// String is a printable representation of all Sorter entries printed in date
// ascending order.
func (s *Sorter) String() string {
	slices.SortFunc(s.dateContents, func(a, b dateContents) int {
		return a.dateTime.Compare(b.dateTime)
	})
	var output strings.Builder
	for _, dc := range s.dateContents {
		_, _ = output.WriteString(dc.contents)
	}
	return output.String()
}
