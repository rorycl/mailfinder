package format

import (
	"bytes"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"text/template"

	"github.com/k3a/html2text"
	"github.com/rorycl/mailfinder/calendar"

	"github.com/rorycl/letters/email"
)

// Format is a type for formatting emails.
type Format struct {
	tpl    *template.Template
	format string
}

// NewFormat creates a new Format.
func NewFormat(formatType string) (*Format, error) {

	var masterTpl *template.Template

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
		"size": func(fi *email.File) string {
			// https://yourbasic.org/golang/formatting-byte-size-to-human-readable-format/
			byteCountSI := func(b int64) string {
				const unit = 1000
				if b < unit {
					return fmt.Sprintf("%d B", b)
				}
				div, exp := int64(unit), 0
				for n := b / unit; n >= unit; n /= unit {
					div *= unit
					exp++
				}
				return fmt.Sprintf("%.1f %cB",
					float64(b)/float64(div), "kMGTPE"[exp]) // hopefully not beyond M!
			}
			return byteCountSI(int64(len(fi.Data)))
		},
		"calendarEntries": func(ics *email.File) []string {
			var reader bytes.Buffer
			_, err := reader.Write(ics.Data)
			if err != nil {
				panic(err)
			}
			calEvents, err := calendar.NewCalendarEvents(&reader)
			if err != nil {
				return []string{fmt.Sprintf("error: %s", err)}
			}
			events := []string{}
			for _, event := range calEvents {
				events = append(events, event.String())
			}
			return events
		},
		"html2text": func(s string) string {
			return html2text.HTML2Text(s)
		},
	}

	// define the "master" template and attach funcs.
	masterTpl = template.New("mailfinder").Funcs(funcs)

	// parse each of the format types into the master template.
	var err error
	masterTpl, err = masterTpl.New("console").Parse(consoleTemplateString)
	if err != nil {
		return nil, fmt.Errorf("console template parsing error: %w", err)
	}
	masterTpl, err = masterTpl.New("index").Parse(indexTemplateString)
	if err != nil {
		return nil, fmt.Errorf("console index parsing error: %w", err)
	}
	masterTpl, err = masterTpl.New("text").Parse(textTemplateString)
	if err != nil {
		return nil, fmt.Errorf("text index parsing error: %w", err)
	}

	// check input formatType is valid
	if masterTpl.Lookup(formatType) == nil {
		return nil, errors.New("invalid format provided to NewFormat")
	}
	return &Format{
		tpl:    masterTpl,
		format: formatType,
	}, nil
}

// Summarize an email into a string by executing a template, or returns an error.
func (f *Format) Summarize(email *email.Email) (string, error) {
	var output bytes.Buffer
	err := f.tpl.ExecuteTemplate(&output, f.format, email)
	if err != nil {
		return "", fmt.Errorf("template execution for format %s error: %w", f.format, err)
	}
	return output.String(), nil
}
