package text

import (
	"github.com/rorycl/mailfinder/sorter"
)

// Note that an empty line at the end is intended.
var textTemplate string = `Date        : {{.Headers.Date.Format "2006-01-02T15:04:05 MST"}}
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

{{ if .HTML}}
{{- .HTML|html2text }}
{{- else }}
{{- if .EnrichedText }}
{{- .EnrichedText|html2text }}
{{- else }}
{{- .Text }}
{{- end }}
{{ end }}

{{- if .Files }}
Attachments :
{{- range $ii, $fi := .Files }}
{{- if $fi|isCalendar }}
[{{ $ii }}] calendar invitation: {{ $fi|calendarPrint }}
{{- else }}
[{{ $ii }}] {{ $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }})
{{- end }}{{/* end isCalendar test */}}
{{- end }}{{/* end range */}}
{{- end }}{{/* end files if */}}

`

// NewTextSorter uses sorter.Sorter
func NewTextSorter() (*sorter.Sorter, error) {
	outputTpl := &textTemplate
	return sorter.NewSorter(outputTpl)
}
