package indexer

import (
	"bytes"
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/rorycl/mailfinder/calendar"

	"github.com/rorycl/letters/email"
)

// indexTemplate is a template for printing a date-oriented index of emails.
// The desired outputis as below. See __ref_1__ for some info.
// Note that image type/name info should be skipped for "image/image".
// Calendar ics file reading not clear.
/*
2006-01-02T15:04 From: <from>
                 To  : <to....>
				 Cc  : <cc....>
				 ID  : <message id>
				 [1] [attach 1 name] [attach 0 name]
				 [2] [attach 2 type] [attach 1 name]
				 [3] [calendar/ics] [title] from 2006-01-02T15:04 to 15:04

*/
// Note that an empty line at the end is intended.
var indexTemplate string = `{{ .Headers.Date.Format "2006-01-02 15:04"  }}
   Subject: {{ .Headers.Subject }}
   From   : {{ index .Headers.From 0 }}
   To     : {{.Headers.To|commajoin}}
{{- if .Headers.Cc }}
   Cc     : {{.Headers.Cc|commajoin}}
{{- end }}
   ID     : {{.Headers.MessageID}}
{{- $filteredFiles := .Files|filterOutImages }}
{{- if $filteredFiles }}
   Attachments:
{{- range $ii, $fi := $filteredFiles }}
{{- if $fi|isCalendar }}
   [{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}
{{- else }}
   [{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }})
{{- end }}{{/* end isCalendar test */}}
{{- end }}{{/* end filteredFiles test */}}
{{- end }}

`

// indexMapper is a type to help index emails by time. The type allows for mutex
// protecting writing to the mapper map. A template is used for printing.
type IndexMapper struct {
	indexMapMutex sync.Mutex
	mapper        map[time.Time]string
	template      *template.Template
}

// NewIndexMapper creates a new IndexMapper.
func NewIndexMapper() (*IndexMapper, error) {
	tpl := template.New("tpl")
	// Functions to use in the template.
	funcs := template.FuncMap{
		"commajoin": func(addresses []*mail.Address) string {
			emails := []string{}
			for _, a := range addresses {
				emails = append(emails, a.Address)
			}
			return strings.Join(emails, ", ")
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
	}
	tpl.Funcs(funcs)
	tpl, err := tpl.Parse(indexTemplate)
	if err != nil {
		return nil, fmt.Errorf("new index template parsing error: %w", err)
	}
	return &IndexMapper{
		mapper:   map[time.Time]string{},
		template: tpl,
	}, nil
}

// summarizeEmail summarizes an email into a string by executing a template, or returns
// an error.
func (im *IndexMapper) summarizeEmail(email *email.Email) (string, error) {
	var output bytes.Buffer
	err := im.template.Execute(&output, email)
	if err != nil {
		return "", fmt.Errorf("template execution error: %w", err)
	}
	return output.String(), nil
}

// Add adds an email entry to the map. Mutex locking is required to ensure that
// additions to the indexMap are concurrent safe. (mailboxoperator concurrently
// processes mbox and maildir mailboxes.) The summarized email only is stored, to avoid
// memory bloat.
func (im *IndexMapper) Add(e *email.Email) error {
	im.indexMapMutex.Lock()
	defer im.indexMapMutex.Unlock()
	summary, err := im.summarizeEmail(e)
	if err != nil {
		return fmt.Errorf("add error: %w", err)
	}
	im.mapper[e.Headers.Date] = summary
	return nil
}

// String is a printable representation of all IndexMapper entries printed in date
// order.
func (im *IndexMapper) String() string {
	sortKeys := []time.Time{}
	for k := range im.mapper {
		sortKeys = append(sortKeys, k)
	}
	sort.Slice(sortKeys, func(i, j int) bool {
		return sortKeys[i].Before(sortKeys[j])
	})
	var output strings.Builder
	for _, ti := range sortKeys {
		_, _ = output.WriteString(im.mapper[ti])
	}
	return output.String()
}
