package index

import (
	"github.com/rorycl/mailfinder/sorter"
)

// indexTemplate is a template for printing a date-oriented index of emails.
// Note that an empty line at the end is intended.
var indexTemplate string = `{{.Headers.Date.Format "2006-01-02T15:04:05Z07:00"}}
   From        : {{ index .Headers.From 0 }}
{{- range $ii, $add := .Headers.To }}
{{- if eq $ii 0 }}
   To          : {{$add}}
{{- else }}
                 {{$add}}
{{- end }}{{/* eq end */}}
{{- end }}
{{- if .Headers.Cc }}
   Cc          : {{.Headers.Cc|addressCommaJoin}}
{{- end }}
   Subject     : {{ .Headers.Subject }}
   ID          : {{.Headers.MessageID}}
{{- if .Headers.InReplyTo }}
   In-Reply-To : {{.Headers.InReplyTo|commaJoin}}
{{- end }}
{{- if .Headers.References }}
{{- range $ii, $ref := .Headers.References }}
{{- if eq $ii 0 }}
   References  : {{ $ref }}
{{- else }}
                 {{ $ref }}
{{- end }}{{/* end ref */}}
{{- end }}{{/* end ref range */}}
{{- end }}

{{- $filteredFiles := .Files|filterOutImages }}
{{- range $ii, $fi := $filteredFiles }}
{{- if eq $ii 0 }}
   Attachments : {{ if $fi|isCalendar }}[{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}{{ else }}[{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }}){{ end }}
{{- else }}
                 {{ if $fi|isCalendar }}[{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}{{ else }}[{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }}){{ end }}
{{- end }}{{/* end eq test */}}
{{- end }}{{/* end filteredFiles test */}}

`

// NewIndexSorter uses sorter.Sorter
func NewIndexSorter() (*sorter.Sorter, error) {
	outputTpl := &indexTemplate
	return sorter.NewSorter(outputTpl)
}
