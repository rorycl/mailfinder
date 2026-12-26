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
	template *template.Template
}

// NewFormat creates a new Format.
func NewFormat(formatType string) (*Format, error) {

	var outputTemplate string

	switch formatType {
	case "console":
		outputTemplate = consoleTemplate
	case "index":
		outputTemplate = indexTemplate
	case "text":
		outputTemplate = textTemplate
	default:
		return nil, errors.New("invalid format provided to NewFormat")
	}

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
	tpl, err := tpl.Parse(outputTemplate)
	if err != nil {
		return nil, fmt.Errorf("format template parsing error: %w", err)
	}
	return &Format{
		template: tpl,
	}, nil
}

// Summarize an email into a string by executing a template, or returns an error.
func (f *Format) Summarize(email *email.Email) (string, error) {
	var output bytes.Buffer
	err := f.template.Execute(&output, email)
	if err != nil {
		return "", fmt.Errorf("template execution error: %w", err)
	}
	return output.String(), nil
}
