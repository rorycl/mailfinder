package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rorycl/mailfinder/format"
	"github.com/rorycl/mailfinder/sorter"
	"github.com/rorycl/mailfinder/summary"

	"github.com/k3a/html2text"
	"github.com/rorycl/letters"
	"github.com/rorycl/letters/email"
	"github.com/rorycl/letters/parser"
	"github.com/rorycl/mailboxoperator/mbox"
)

// addStringer is an interface for types providing an email `Add` and set summary
// `String` function.
type addStringer interface {
	Add(e *email.Email) error
	String() string
}

// Finder is a struct with settings for performing mail finding
type Finder struct {
	searchers         []*regexp.Regexp
	matchers          []string
	headerKeys        []string
	headersOnly       bool
	skipParsingErrors bool
	dateFrom, dateTo  time.Time
	processed         int
	found             int
	foundMutex        sync.Mutex
	emailParser       *parser.Parser
	// output type and writers. mboxwriter is separated from the general writer.
	outputType string
	fileWriter io.Writer
	mboxWriter *mbox.MboxWriter
	// summarizer is the type providing email summaries through add & string functions
	summarizer addStringer
}

// searchText searches only for text content
func (f *Finder) searchText(content string, mc *matchCount) bool {
	return mc.search(content, f)
}

// searchEnrichedText redirects to searchHTML
func (f *Finder) searchEnrichedText(content string, mc *matchCount) bool {
	return f.searchHTML(content, mc)
}

// searchHTML converts html to text and then searches via searchText
func (f *Finder) searchHTML(content string, mc *matchCount) bool {
	plainText := html2text.HTML2Text(content)
	return f.searchText(plainText, mc)
}

// searchHeaders counts matches against searchers amongst the supplied
// header strings to search
func (f *Finder) searchHeaders(headers email.Headers) *matchCount {

	mc, err := newMatchCount(len(f.searchers) + len(f.matchers))
	if err != nil {
		panic(fmt.Sprintf("invalid initialisation of NewMatchCount %s", err))
	}

	if len(f.headerKeys) == 0 {
		return mc
	}

	findFromAddresses := func(addresses ...*mail.Address) {
		for _, a := range addresses {
			if mc.search(a.Name, f) {
				return
			}
			if mc.search(a.Address, f) {
				return
			}
		}
	}

	findFromString := func(str string) {
		mc.search(str, f)
	}

	for _, k := range f.headerKeys {
		switch k {
		case "Sender":
			findFromAddresses(headers.Sender)
		case "From":
			findFromAddresses(headers.From...)
		case "ReplyTo":
			findFromAddresses(headers.ReplyTo...)
		case "To":
			findFromAddresses(headers.To...)
		case "Cc":
			findFromAddresses(headers.Cc...)
		case "Subject":
			findFromString(headers.Subject)
		case "MessageID":
			findFromString(headers.MessageID)
		}
	}
	return mc
}

// addFound records processing numbers
func (f *Finder) addFound(b bool) {
	f.foundMutex.Lock()
	defer f.foundMutex.Unlock()
	f.processed++
	if b {
		f.found++
	}
}

// Summary prints a summary of the count of processed and found emails.
func (f *Finder) Summary() string {
	return fmt.Sprintf("processed %d found %d emails", f.processed, f.found)
}

// Output may provide output at the end of a run of processing (`Operate` calls).
func (f *Finder) Output() error {
	switch f.outputType {
	case "mbox":
		return nil
	}
	if f.summarizer == nil {
		return errors.New("uninitialised summarizer Output")
	}
	_, err := fmt.Fprintln(f.fileWriter, f.summarizer)
	return err
}

// inDate determines if the supplied date is between dateFrom and dateTo
func (f *Finder) inDate(d time.Time) bool {
	if !f.dateFrom.IsZero() && d.Before(f.dateFrom) {
		return false
	}
	if !f.dateTo.IsZero() && d.After(f.dateTo) {
		return false
	}
	return true
}

// NewFinder creates a new Finder using options described in
// ProgramOptions. NewFinder allows a finder to be initialised with many
// options and validation to occur in a single operation.
//
// Note that a Finder should be shared amoungst different calls to
// Operate rather than being reinitialised where Finder options are the
// same.
func NewFinder(po *ProgramOptions) (*Finder, error) {
	if (len(po.regexes) + len(po.matchers)) == 0 {
		return nil, errors.New("no regexps or matchers provided")
	}
	if po.headersOnly && len(po.headers) == 0 {
		return nil, errors.New("no headers provided for headersOnly search")
	}

	f := Finder{
		searchers:         po.regexes,
		matchers:          po.matchers,
		headersOnly:       po.headersOnly,
		headerKeys:        po.headers,
		skipParsingErrors: po.skipParsingErrors,
		dateFrom:          po.dateFrom,
		dateTo:            po.dateTo,
	}

	// Setup file for output if necessary. File exists checks have already been made.
	f.outputType = po.outputType
	f.fileWriter = po.outputFile
	var err error
	switch f.outputType {
	case "mbox":
		f.mboxWriter, err = mbox.NewMboxWriter(f.fileWriter)
		if err != nil {
			return nil, fmt.Errorf("NewFinder error: %w", err)
		}
	case "summary":
		f.summarizer = summary.NewSummary()
	case "text":
		formatter, err := format.NewFormat("text")
		if err != nil {
			return nil, fmt.Errorf("format error %w", err)
		}
		f.summarizer, err = sorter.NewSorter(formatter)
		if err != nil {
			return nil, fmt.Errorf("could not initialise text sorter %w", err)
		}
	case "console":
		formatter, err := format.NewFormat("console")
		if err != nil {
			return nil, fmt.Errorf("format error %w", err)
		}
		f.summarizer, err = sorter.NewSorter(formatter)
		if err != nil {
			return nil, fmt.Errorf("could not initialise console sorter %w", err)
		}
	case "index":
		formatter, err := format.NewFormat("index")
		if err != nil {
			return nil, fmt.Errorf("format error %w", err)
		}
		f.summarizer, err = sorter.NewSorter(formatter)
		if err != nil {
			return nil, fmt.Errorf("could not initialise index sorter %w", err)
		}
	default:
		return nil, errors.New("output type not known")
	}

	// Setup parsing options.
	if f.headersOnly {
		f.emailParser = letters.NewParser(
			parser.WithHeadersOnly(),
		)
	} else {
		// only consider attachments with a "text" content disposition
		onlyProcessTextAttachments := func(fe *email.File) error {
			if !strings.HasPrefix(fe.ContentInfo.Type, "text/") {
				return nil
			}
			var err error
			fe.Data, err = io.ReadAll(fe.Reader)
			return err
		}
		f.emailParser = letters.NewParser(
			parser.WithCustomFileFunc(
				onlyProcessTextAttachments,
			),
		)
	}
	return &f, nil
}

// Finder searches parts of an email for the given regexp, including (where
// provided) searching the provided email headers set out in headerKeys.
// Operate fulfills the "Operator" interface required by
// mailboxoperator.
func (f *Finder) Operate(r io.Reader) error {

	buf := &bytes.Buffer{}
	tee := io.TeeReader(r, buf)

	email, err := f.emailParser.Parse(tee)
	if err != nil {
		if !f.skipParsingErrors {
			return err
		}
		// todo -- percolate this error wrapped in a skippable error type
		fmt.Println(err)
		return nil
	}

	// early date filter
	if !f.inDate(email.Headers.Date) {
		f.addFound(false)
		return nil
	}

	// search headers
	mc := f.searchHeaders(email.Headers)
	ok := mc.found()
	if f.headersOnly {
		if !ok { // return early
			f.addFound(false)
			return nil
		}
		// drain tee to allow buf to be written to output
		_, err = io.ReadAll(tee)
		if err != nil {
			return fmt.Errorf("tee draining error %w", err)
		}
	}

	// search content
	if email.Text != "" && !ok {
		ok = f.searchText(email.Text, mc)
	}
	if email.EnrichedText != "" && !ok {
		ok = f.searchEnrichedText(email.EnrichedText, mc)
	}
	if email.HTML != "" && !ok {
		ok = f.searchHTML(email.HTML, mc)
	}
	if len(email.Files) > 0 && !ok {
	LOOP:
		for _, fi := range email.Files {
			switch fi.ContentInfo.Type {
			case "text/plain":
				if ok = f.searchText(string(fi.Data), mc); ok {
					break LOOP
				}
			case "text/enriched":
				if ok = f.searchEnrichedText(string(fi.Data), mc); ok {
					break LOOP
				}
			case "text/html":
				if ok = f.searchHTML(string(fi.Data), mc); ok {
					break LOOP
				}
			}
		}
	}

	if !ok {
		f.addFound(false)
		return nil
	}
	f.addFound(true)

	switch f.outputType {
	case "mbox":
		_, err = f.mboxWriter.Add(
			email.Headers.From[0].Address,
			email.Headers.Date,
			string(email.Headers.MessageID),
			buf,
		)
		return err

	case "summary", "text", "console", "index":
		err := f.summarizer.Add(email)
		if err != nil {
			return fmt.Errorf("error adding to sorter: %w", err)
		}
	}
	return nil
}
