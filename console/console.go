package console

import (
	"github.com/rorycl/mailfinder/sorter"
)

// consoleTemplate is a template for printing a date-oriented list of emails with one
// line per email.
var consoleTemplate string = `
{{- .Headers.Date.Format "2006-01-02T15:04:05Z07:00" }}|
{{- index .Headers.From 0 }}|
{{- .Headers.To|addressCommaJoin }}|
{{- .Headers.Subject }}|
{{- .Headers.MessageID }}
`

// NewConsoleSorter uses sorter.Sorter
func NewConsoleSorter() (*sorter.Sorter, error) {
	outputTpl := &consoleTemplate
	return sorter.NewSorter(outputTpl)
}
