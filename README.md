# mailfinder
Search emails in mbox or maildir directories.

version 0.0.18 : 23 December 2026 : output to file or stdout

A programme to search for emails in mbox or maildir format by (golang)
regular expressions, saving matched emails to an mbox, email textfile
summary, index of headers and attachments or one-line console summary.
Each provided mbox or maildir mailbox is searched concurrently. Email
parsing errors are optionally skipped.

This program uses:

* [github.com/rorycl/letters](https://github.com/rorycl/letters), which
  offers good language support and the ability to search text*
  content-type inline and attached files.

* [mailboxoperator](https://github.com/rorycl/mailboxoperator) for
  concurrent parsing of mailboxes including those in maildir format and
  mbox format mailboxes in uncompressed, xz, gzip and bzip2 compressed
  formats.

```
Usage:
  mailfinder [options] OutputFile

version 0.0.18

Find email in mbox and maildirs using one or more golang regular
expressions and/or string matchers. At least one mbox or maildir mailbox
must be specified. Searches can optionally be extended to some header
fields specified individually or by using the Headers option.

Output may be to a file or stdout, in mbox format, a text summary
(useful for AI agents), a single line summary for consoles, or a
date-ordered index of headers and attachments.

All regular expressions and string matchers provided must match.
(See https://yourbasic.org/golang/regexp-cheat-sheet/ for a primer on
golang's flavour of regular expressions.)

For boolean flags (such as From, To, Headers, etc.) only supply the flag
to include that item. For example, -s or --subject includes searching of
the subject lines of emails.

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
             -m 'Re: Friday' -r "fire.*safety" -t "textfile" \
			 text.txt OutputFile...

Application Options:
  -d, --maildir=     path to maildirs
  -b, --mbox=        path to mboxes
  -r, --regex=       golang regular expressions for search
  -m, --matcher=     string expressions for search
      --from         also search email From header
      --to           also search email To header
      --cc           also search email Cc header
      --subject      also search email Subject header
      --messageid    also search messageid header
  -a, --headers      search email From, To, Cc, Subject and MessageID headers
  -k, --dontskip     don't skip email parsing errors
  -H, --headersonly  don't search bodies
      --datefrom=    inclusive date from which to search (2006-01-02 format)
      --dateto=      inclusive date to which to search (2006-01-02 format)
  -w, --workers=     number of worker goroutines (default: 8)
  -t, --outputtype=  output type (mbox, textfile, console or index) (default: mbox)

Help Options:
  -h, --help         Show this help message

Arguments:
  OutputFile:        single output file (must not already exist) or - for stdout

```

## License

This project is licensed under the [MIT Licence](LICENCE).
