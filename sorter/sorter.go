package sorter

import (
	"fmt"
	"io"
	"slices"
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
	w            io.Writer
}

// NewSorter creates a new Sorter.
func NewSorter(sz Summarizer, w io.Writer) (*Sorter, error) {
	return &Sorter{
		dateContents: []dateContents{},
		summarizer:   sz,
		w:            w,
	}, nil
}

// Add adds an email entry to the dateContents slice. (mailboxoperator concurrently
// processes mbox and maildir mailboxes.) The summarized email only is stored, to avoid
// memory bloat. The provided io.Reader of the raw email contents is ignored.
func (s *Sorter) Add(e *email.Email, _ io.Reader) error {
	summary, err := s.summarizer.Summarize(e)
	if err != nil {
		return fmt.Errorf("add error: %w", err)
	}
	s.dateContents = append(s.dateContents, dateContents{e.Headers.Date, summary})
	return nil
}

// Flush writes a printable representation of the Sorter entries to the Writer.
func (s *Sorter) Flush() error {
	slices.SortFunc(s.dateContents, func(a, b dateContents) int {
		return a.dateTime.Compare(b.dateTime)
	})
	for _, dc := range s.dateContents {
		if _, err := io.WriteString(s.w, dc.contents); err != nil {
			return fmt.Errorf("writing error: %w", err)
		}
	}
	return nil
}
