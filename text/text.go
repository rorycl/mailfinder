package text

import (
	"github.com/rorycl/mailfinder/sorter"
)

// textTemplate is a template for printing out a text summary of an email including
// headers, body (preferring text, then enriched text, then html) and a listed summary
// of attachments by file name. The contents of attachments aren't processed.
var textTemplate string = `Date        : {{.Headers.Date.Format "2006-01-02T15:04:05Z07:00"}}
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

{{ if .Text}}
{{- .Text|filterOutWindowsReturns }}
{{- else }}
{{- if .EnrichedText }}
{{- .EnrichedText|html2text|filterOutWindowsReturns }}
{{- else }}
{{- .HTML|html2text|filterOutWindowsReturns }}
{{- end }}
{{ end }}

{{- range $ii, $fi := .Files }}
{{- if eq $ii 0 }}

Attachments : {{ if $fi|isCalendar }}[{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}{{ else }}[{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }}){{ end }}
{{- else }}
              {{ if $fi|isCalendar }}[{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}{{ else }}[{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }}){{ end }}
{{- end }}{{/* end eq test */}}
{{- end }}{{/* end range */}}

`

// NewTextSorter uses sorter.Sorter
func NewTextSorter() (*sorter.Sorter, error) {
	outputTpl := &textTemplate
	return sorter.NewSorter(outputTpl)
}
