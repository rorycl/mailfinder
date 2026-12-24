package console

import (
	"github.com/rorycl/mailfinder/sorter"
)

var consoleTemplate string = `
{{- .Headers.Date.Format "2006-01-02T15:04" }}|
{{- index .Headers.From 0 }}|
{{- .Headers.To|commajoin }}|
{{- .Headers.Subject }}|
{{- .Headers.MessageID }}
`

// NewConsoleSorter uses sorter.Sorter
func NewConsoleSorter() (*sorter.Sorter, error) {
	outputTpl := &consoleTemplate
	return sorter.NewSorter(outputTpl)
}
