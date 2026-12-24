package index

import (
	"github.com/rorycl/mailfinder/sorter"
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
   Subject     : {{ .Headers.Subject }}
   From        : {{ index .Headers.From 0 }}
   To          : {{.Headers.To|commajoin}}
{{- if .Headers.Cc }}
   Cc          : {{.Headers.Cc|commajoin}}
{{- end }}
   ID          : {{.Headers.MessageID}}
{{- if .Headers.InReplyTo }}
   In-Reply-To : {{.Headers.InReplyTo}}
{{- end }}
{{- if .Headers.References }}
   References  : {{.Headers.References|commajoin}}
{{- end }}
{{- $filteredFiles := .Files|filterOutImages }}
{{- if $filteredFiles }}
   Attachments :
{{- range $ii, $fi := $filteredFiles }}
{{- if $fi|isCalendar }}
   [{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}
{{- else }}
   [{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }})
{{- end }}{{/* end isCalendar test */}}
{{- end }}{{/* end filteredFiles test */}}
{{- end }}

`

// NewIndexSorter uses sorter.Sorter
func NewIndexSorter() (*sorter.Sorter, error) {
	outputTpl := &indexTemplate
	return sorter.NewSorter(outputTpl)
}
