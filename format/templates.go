package format

// consoleTemplateString is a template for printing a date-oriented list of emails with
// one line per email.
var consoleTemplateString = `
{{- .Headers.Date.Format "2006-01-02T15:04:05Z07:00" }}|
{{- index .Headers.From 0 }}|
{{- .Headers.To|addressCommaJoin }}|
{{- .Headers.Subject }}|
{{- .Headers.MessageID }}
`

// indexTemplateString is a template for printing a date-oriented index of emails. Note
// that an empty line at the end is intended.
var indexTemplateString = `{{.Headers.Date.Format "2006-01-02T15:04:05Z07:00"}}
   From        : {{ index .Headers.From 0 }}
{{- range $ii, $add := .Headers.To }}
{{- if eq $ii 0 }}
   To          : {{$add}}
{{- else }}
                 {{$add}}
{{- end }}{{/* eq end */}}
{{- end }}
{{- range $ii, $cc  := .Headers.Cc }}
{{- if eq $ii 0 }}
   Cc          : {{ $cc }}
{{- else }}
                 {{ $cc }}
{{- end }}{{/* end cc */}}
{{- end }}{{/* end cc range */}}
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

{{- $filteredFiles := .Files|filterOutImages }}{{/* attachments */}}
{{- range $ii, $fi := $filteredFiles }}
	{{- if eq $ii 0 }}
   Attachments : [{{ $ii }}] {{ if $fi|isCalendar }}calendar invitation:{{ end -}}
	{{- else }}
                 [{{ $ii }}] {{ if $fi|isCalendar }}calendar invitation:{{ end -}}
	{{- end }}{{/* end eq test and block */}}
	{{- if $fi|isCalendar }}
		{{- range $cal := $fi|calendarEntries }}
                     * {{ $cal }}
		{{- end }}{{/* end calendar entry range */}}
	{{- else -}}
		{{- $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }})
	{{- end }}{{/* end if calendar */}}
{{- end }}{{/* end filteredFiles range */}}

`

// textTemplateString is a template for printing out a text summary of an email including
// headers, body (preferring text, then enriched text, then html) and a listed summary
// of attachments by file name. The contents of attachments aren't processed.
var textTemplateString string = `Date        : {{.Headers.Date.Format "2006-01-02T15:04:05Z07:00"}}
From        : {{ index .Headers.From 0 }}
{{- range $ii, $add := .Headers.To }}
{{- if eq $ii 0 }}
To          : {{$add}}
{{- else }}
              {{$add}}
{{- end }}{{/* eq end */}}
{{- end }}
{{- range $ii, $cc  := .Headers.Cc }}
{{- if eq $ii 0 }}
Cc          : {{ $cc }}
{{- else }}
                 {{ $cc }}
{{- end }}{{/* end cc */}}
{{- end }}{{/* end cc range */}}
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

Attachments : [{{ $ii }}] {{ if $fi|isCalendar }}calendar invitation:{{ end -}}
	{{- else }}
              [{{ $ii }}] {{ if $fi|isCalendar }}calendar invitation:{{ end -}}
	{{- end }}{{/* end eq test and block */}}
	{{- if $fi|isCalendar }}
		{{- range $cal := $fi|calendarEntries }}
                  * {{ $cal }}
		{{- end }}{{/* end calendar entry range */}}
	{{- else -}}
		{{- $fi.Name }} ({{ $fi.FileType}} {{ $fi.ContentInfo.Type }})
	{{- end }}{{/* end if calendar */}}
{{- end }}{{/* end Files range */}}

`
