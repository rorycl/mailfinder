package sorter

import (
	"bytes"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/k3a/html2text"
	"github.com/rorycl/mailfinder/calendar"

	"github.com/rorycl/letters/email"
)

// dateContents records the datetime and materialized contents of an email.
type dateContents struct {
	dateTime time.Time
	contents string
}

// Sorter is a type to help sort emails time order.
type Sorter struct {
	dateContents []dateContents
	template     *template.Template
}

// NewSorter creates a new Sorter.
func NewSorter(outputTpl *string) (*Sorter, error) {

	tpl := template.New("tpl")

	// Functions to use in the template.
	funcs := template.FuncMap{
		"addressCommaJoin": func(addresses []*mail.Address) string {
			emails := []string{}
			for _, a := range addresses {
				emails = append(emails, a.String())
			}
			return strings.Join(emails, ", ")
		},
		"commaJoin": func(strs []string) string {
			return strings.Join(strs, ", ")
		},
		"filterOutImages": func(ats []*email.File) []*email.File {
			filtered := []*email.File{}
			for _, a := range ats {
				if a.FileType == "inline" && (a.ContentInfo.Type == "image/jpeg" || a.ContentInfo.Type == "image/png") {
					continue
				}
				filtered = append(filtered, a)
			}
			return filtered
		},
		"filterOutWindowsReturns": func(s string) string {
			return strings.ReplaceAll(s, "", "")
		},
		"isCalendar": func(fi *email.File) bool {
			return fi.ContentInfo.Type == "text/calendar"
		},
		"calendarPrint": func(ics *email.File) string {
			var reader bytes.Buffer
			_, err := reader.Write(ics.Data)
			if err != nil {
				panic(err)
			}
			calEvent, err := calendar.NewCalendarEvent(&reader)
			if err != nil {
				return fmt.Sprintf("error: %s", err)
			}
			return calEvent.String()
		},
		"html2text": func(s string) string {
			return html2text.HTML2Text(s)
		},
	}
	tpl.Funcs(funcs)
	tpl, err := tpl.Parse(*outputTpl)
	if err != nil {
		return nil, fmt.Errorf("mapper template parsing error: %w", err)
	}
	return &Sorter{
		dateContents: []dateContents{},
		template:     tpl,
	}, nil
}

// summarizeEmail summarizes an email into a string by executing a template, or returns
// an error.
func (s *Sorter) summarizeEmail(email *email.Email) (string, error) {
	var output bytes.Buffer
	err := s.template.Execute(&output, email)
	if err != nil {
		return "", fmt.Errorf("template execution error: %w", err)
	}
	return output.String(), nil
}

// Add adds an email entry to the map. Mutex locking is required to ensure that
// additions to the indexMap are concurrent safe. (mailboxoperator concurrently
// processes mbox and maildir mailboxes.) The summarized email only is stored, to avoid
// memory bloat.
func (s *Sorter) Add(e *email.Email) error {
	summary, err := s.summarizeEmail(e)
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
