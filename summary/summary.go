package summary

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/rorycl/letters/email"
)

// Summary is a type to help identify emails matching a search.
type Summary struct {
	yearMonthCount map[int]int
}

// NewSummary creates a new Summary.
func NewSummary() *Summary {
	return &Summary{yearMonthCount: map[int]int{}}
}

// Add adds an entry in the yearMonthCount map.
func (s *Summary) Add(e *email.Email) error {
	dateMonth, err := strconv.Atoi(e.Headers.Date.Format("200601"))
	if err != nil {
		return fmt.Errorf("could not derive year/month from email header date %s: %w", e.Headers.Date, err)
	}
	if val, ok := s.yearMonthCount[dateMonth]; ok {
		s.yearMonthCount[dateMonth] = val + 1
	} else {
		s.yearMonthCount[dateMonth] = 1
	}
	return nil
}

// String is a printable representation of all Summary entries printed in date
// ascending order.
func (s *Summary) String() string {
	keys := []int{}
	for k := range s.yearMonthCount {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var output strings.Builder
	for _, k := range keys {
		_, _ = output.WriteString(fmt.Sprintf("%d : %d\n", k, s.yearMonthCount[k]))
	}
	return output.String()
}
