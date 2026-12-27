package summary

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"sync"

	"github.com/rorycl/letters/email"
)

// Summary is a type to help identify emails matching a search, summarised by yearmonth
// (such as 202612 representing the year 2026 and the month of December and the number
// of emails dated in that month).
type Summary struct {
	sync.Mutex
	yearMonthCount map[int]int
	w              io.Writer
}

// NewSummary creates a new Summary.
func NewSummary(w io.Writer) *Summary {
	return &Summary{
		yearMonthCount: map[int]int{},
		w:              w,
	}
}

// Add adds an entry in the yearMonthCount map. The io.Reader of the raw email is ignored.
func (s *Summary) Add(e *email.Email, _ io.Reader) error {
	dateMonth, err := strconv.Atoi(e.Headers.Date.Format("200601"))
	if err != nil {
		return fmt.Errorf("could not derive year/month from email header date %s: %w", e.Headers.Date, err)
	}
	s.Lock()
	defer s.Unlock()
	if val, ok := s.yearMonthCount[dateMonth]; ok {
		s.yearMonthCount[dateMonth] = val + 1
	} else {
		s.yearMonthCount[dateMonth] = 1
	}
	return nil
}

// Flush writes a representation of all Summary entries printed in date ascending order.
func (s *Summary) Flush() error {
	keys := []int{}
	for k := range s.yearMonthCount {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if _, err := fmt.Fprintf(s.w, "%d : %d\n", k, s.yearMonthCount[k]); err != nil {
			return err
		}
	}
	return nil
}
