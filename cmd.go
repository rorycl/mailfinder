package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"time"

	"github.com/jessevdk/go-flags"
)

// CmdOptions are flag options which consume os.Args input. CmdOptions
// are fed to ProgramOptions during parsing of the flags..
type CmdOptions struct {
	Maildirs    []string `short:"d" long:"maildir" description:"path to maildirs"`
	Mboxes      []string `short:"b" long:"mbox" description:"path to mboxes"`
	Regexes     []string `short:"r" long:"regex" description:"golang regular expressions for search"`
	Matchers    []string `short:"m" long:"matcher" description:"string expressions for search"`
	From        bool     `long:"from" description:"also search email From header"`
	To          bool     `long:"to" description:"also search email To header"`
	Cc          bool     `long:"cc" description:"also search email Cc header"`
	Subject     bool     `long:"subject" description:"also search email Subject header"`
	MessageID   bool     `long:"messageid" description:"also search messageid header"`
	Headers     bool     `short:"H" long:"headers" description:"search email From, To, Cc, Subject and MessageID headers"`
	DontSkip    bool     `short:"k" long:"dontskip" description:"don't skip email parsing errors"`
	OnlyHeaders bool     `short:"O" long:"onlyheaders" description:"don't search bodies or text/* attachments"`
	DateFrom    string   `long:"datefrom" description:"inclusive date from which to search (2006-01-02 format)"`
	DateTo      string   `long:"dateto" description:"inclusive date to which to search (2006-01-02 format)"`
	Workers     int      `short:"w" long:"workers" description:"number of worker goroutines" default:"8"`
	OutputType  string   `short:"t" long:"outputtype" description:"output type (mbox, summary, text, console or index)" default:"mbox" choices:"mbox, summary, text, console, index"`
	// output
	Args struct {
		OutputFile []string `description:"single output file (must not already exist) or - for stdout"`
	} `positional-args:"yes" required:"yes" default:"-"`
}

// ProgramOptions are the rationalised CmdOptions required for running the
// program and are passed to NewFinder.
type ProgramOptions struct {
	maildirs          []string         // maildirs to search
	mboxes            []string         // mboxes to search
	regexes           []*regexp.Regexp // compiled search terms
	matchers          []string         // string expressions to search
	headers           []string         // rationalised headers to search
	headersOnly       bool
	skipParsingErrors bool      // skip email parsing errors
	dateFrom, dateTo  time.Time // parsed dates
	workers           int       // number of worker goroutines

	// Output Type and File.
	outputType string // output type: mbox/summary/text/console/index
	outputFile *os.File
}

// Close closes the file handle.
func (po *ProgramOptions) Close() error {
	if po.outputFile.Name() == os.Stdout.Name() {
		return nil
	}
	if err := po.outputFile.Sync(); err != nil {
		return fmt.Errorf("file close flushing error: %w", err)
	}
	return po.outputFile.Close()
}

// dateFmt is the accepted date format
var dateFmt string = "2006-01-02"

// toDate parses a string into a time.Time or errors
func toDate(s string) (time.Time, error) {
	return time.Parse(dateFmt, s)
}

// aggregateHeaders aggregates header options into options.headers
func (o *CmdOptions) aggregateHeaders() []string {
	a := map[string]bool{}
	if o.From {
		a["From"] = true
	}
	if o.To {
		a["To"] = true
	}
	if o.Cc {
		a["Cc"] = true
	}
	if o.Subject {
		a["Subject"] = true
	}
	if o.MessageID {
		a["MessageID"] = true
	}
	if o.Headers {
		a = map[string]bool{
			"From":      true,
			"To":        true,
			"Cc":        true,
			"Subject":   true,
			"MessageID": true,
		}
	}
	v := []string{}
	for k := range a {
		v = append(v, k)
	}
	return v
}

var cmdTpl string = `[options] OutputFile

version %s

Find email in mbox and maildirs using one or more golang regular
expressions and/or string matchers. At least one mbox or maildir mailbox
must be specified. Searches can optionally be extended to some header
fields specified individually or by using the Headers option.

Output may be to a file or stdout, in mbox format, a year/month count
summary (useful for AI agents), a single line console summary, a
date-ordered index of headers and attachments, or a text representation
of each email's headers, body and attchment listing.

All regular expressions and string matchers provided must match.
(See https://yourbasic.org/golang/regexp-cheat-sheet/ for a primer on
golang's flavour of regular expressions.)

For boolean flags (such as From, To, Headers, etc.), only supply the
flag to include that item. For example, --subject includes searching
of the subject lines of emails.

Mbox format files can also be xz, gz or bz2 compressed. Decompression
is transparent.

Each mailbox (mbox or maildir) is searched concurrently and searching
and output mailbox writing done by a number of workers, with the number
set by the -w/--workers switch. Due to the use of concurrency,
date-ordered output is only available for the 'index' output format.

Emails are de-duplicated by message id.

e.g. 

  mailfinder --headers -d maildir1 -b mbox2.xz -b mbox3 \
             -r "fire.*safety" output.mbox

or, to search and output a console summary to stdout:

  mailfinder --headers -b mbox3 -r "fire.*safety" -t "console" -

or, to search by both regular expression and strings and output a text
file summary:

  mailfinder --headers -d maildir1 -b mbox2.xz -b mbox3 \
             -m 'Re: Friday' -r "fire.*safety" -t "text" `

// checkFileExists checks if a file exists
func checkFileExists(path string) bool {
	p, err := os.Stat(path)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return false
	}
	if p.IsDir() {
		return false
	}
	return true
}

// checkDirExists checks if a directory exists
func checkDirExists(path string) bool {
	p, err := os.Stat(path)
	if err != nil && errors.Is(err, os.ErrNotExist) {
		return false
	}
	if !p.IsDir() {
		return false
	}
	return true
}

// ParserError indicates a parser error
type ParserError struct {
	err error
}

func (p ParserError) Error() string {
	return fmt.Sprintf("%v", p.err)
}

// ParseOptions parses the command line options and returns a pointer to
// a ProgramOptions struct.
func ParseOptions() (*ProgramOptions, error) {

	var options CmdOptions
	var parser = flags.NewParser(&options, flags.Default)
	parser.Usage = fmt.Sprintf(cmdTpl, version)

	if _, err := parser.Parse(); err != nil {
		return nil, ParserError{err}
	}

	po := ProgramOptions{}

	// all maildirs and mailboxes
	if (len(options.Maildirs) + len(options.Mboxes)) == 0 {
		return nil, ParserError{errors.New("no maildirs or mboxes found")}
	}
	// maildirs
	for _, d := range options.Maildirs {
		if !checkDirExists(d) {
			return nil, fmt.Errorf("maildir %s does not exist", d)
		}
	}
	// mboxes
	for _, m := range options.Mboxes {
		if !checkFileExists(m) {
			return nil, fmt.Errorf("mbox %s does not exist", m)
		}
	}
	po.maildirs = options.Maildirs
	po.mboxes = options.Mboxes

	// all search matchers
	if len(options.Regexes) == 0 && len(options.Matchers) == 0 {
		return nil, errors.New("no regular expressions or string matchers provided")
	}
	// regex matchers
	for i, r := range options.Regexes {
		rr, err := regexp.Compile(r)
		if err != nil {
			return nil, fmt.Errorf("regular expression %d did not compile: %s", i, err)
		}
		po.regexes = append(po.regexes, rr)
	}
	// string matchers
	for _, r := range options.Matchers {
		if len(r) < 5 {
			return nil, fmt.Errorf("matcher %s is less than 5 characters in length", r)
		}
	}
	po.matchers = options.Matchers

	// dates
	var err error
	if options.DateFrom != "" {
		po.dateFrom, err = toDate(options.DateFrom)
		if err != nil {
			return nil, fmt.Errorf("date %s is not in 2006-01-02 format: %w", options.DateFrom, err)
		}
	}
	if options.DateTo != "" {
		po.dateTo, err = toDate(options.DateTo)
		if err != nil {
			return nil, fmt.Errorf("date %s is not in 2006-01-02 format: %w", options.DateTo, err)
		}
	}
	if !po.dateFrom.IsZero() && !po.dateTo.IsZero() {
		if po.dateTo.Before(po.dateFrom) {
			return nil, fmt.Errorf("to date %s is before from date %s", po.dateTo.Format("2006-01-02"), po.dateFrom.Format("2006-01-02"))
		}
	}

	// goroutine workers
	if options.Workers < 1 {
		return nil, errors.New("at least 1 worker is needed to process work")
	}
	if got, want := options.Workers, runtime.NumCPU()*4; got > want {
		return nil, fmt.Errorf("it is inadvisable to have workers of more than four times system cpus (%d)", runtime.NumCPU())
	}
	po.workers = options.Workers

	// check output type
	switch options.OutputType {
	case "mbox", "summary", "text", "console", "index":
		po.outputType = options.OutputType
	default:
		return nil, errors.New("output type must be one of mbox, text, summary, console or index")
	}

	// check outputfile
	if len(options.Args.OutputFile) != 1 {
		return nil, errors.New("output file not provided (use - for stdout)")
	}
	outputFile := options.Args.OutputFile[0]
	if outputFile == "-" {
		po.outputFile = os.Stdout
	} else {
		if checkFileExists(outputFile) {
			return nil, fmt.Errorf("output file %q already exists", outputFile)
		}
		po.outputFile, err = os.Create(outputFile)
		if err != nil {
			return nil, fmt.Errorf("could not create file %q: %w", options.Args.OutputFile, err)
		}
	}

	// skip errors
	po.skipParsingErrors = !options.DontSkip

	// aggregate the headers
	po.headers = options.aggregateHeaders()
	po.headersOnly = options.OnlyHeaders // don't search email body or text/* attachments

	if po.headersOnly && len(po.headers) == 0 {
		return nil, errors.New("to use headersonly a header option must also be selected")
	}

	return &po, nil
}
