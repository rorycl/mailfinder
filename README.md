# mailfinder
Search emails in mbox or maildir directories.

A programme to search for emails in mbox or maildir format by string
match or (golang) regular expressions, outputting matched emails to a
year/month count summary, one line header `console` output, header and
attachments `index`, a `text` version of each email or to an mbox format
mailbox. Each provided mbox or maildir mailbox is searched concurrently.
Email parsing errors are optionally skipped.

By default, searches are made of the text/enriched and html bodies and
text/* content type attachments. Header fields (like Subject or From)
are ignored unless explicitly added to the search using flags like `--
subject` or `--headers`. Note that `text` summaries do not show
attachment contents where matches may have occurred.

`mailfinder` may be useful for legal or other discovery purposes, or for
AI agents to investigate email records. Agents may use an iterative
process first using the `summary` output format and then moving on to
the more verbose `index` and `text` output formats to minimise the
consumption of tokens, with option of materialising emails of interest
to an mbox on disk. Please refer to [skills.md](./skills.md).


## Output formats

The `summary` output is in the following format:

```
202301 : 0
202302 : 9
202303 : 3
202309 : 1
202310 : 0
202311 : 0
```

The `console` output is a simple one-line format as follows:

```
2026-12-19T12:15:19Z|"Rumple Stiltskin" <7895@testingtesting.net>|<7895032@gmail.com>|Test email no. 2|ayZ1VgZgFK_EnS9Q@testingtesting.net
```

The `index` output is in the following format:

```
2026-12-19T12:15:19Z
   From        : "Rumple Stiltskin" <7895@testingtesting.net>
   To          : <7895032@gmail.com>
   Subject     : Test email no. 2
   ID          : ayZ1VgZgFK_EnS9Q@testingtesting.net
   Attachments : [0] test_file_1.pdf (attachment application/pdf)
                 [1] calendar invitation: 
                     * Report Handover - 2026-12-15 from 10:00 to 11:00 (recurring: false)

2026-12-19T12:14:22Z
   From        : "Rumple Stiltskin" <7895@testingtesting.net>
   To          : <7895032@gmail.com>
   Subject     : Test email
   ID          : ayZ1HrVXoI5uZ0Wm@testingtesting.net
   Attachments : [0] test_image.png (attachment image/png)
                 [1] test_file_1.pdf (attachment application/pdf)
                 [2] calendar invitation: 
                     * Report Handover - 2026-12-15 from 10:00 to 11:00 (recurring: false)
```

with `Reply-To` and `References` fields shown if applicable.

The `text` representations of emails are similarly formatted, but
include the body text, enriched text or html with the latter two
rendered as plain text:

```
Date        : 2026-12-19T12:14:22Z
From        : "Rumple Stiltskin" <7895@testingtesting.net>
To          : <7895032@gmail.com>
Subject     : Test email
ID          : ayZ1HrVXoI5uZ0Wm@testingtesting.net

This test email includes:

A test pdf
An attached image (not inline)
And an ics file

Attachments : [0] test_image.png (attachment image/png)
              [1] test_file_1.pdf (attachment application/pdf)
              [2] calendar invitation: 
                  * Report Handover - 2026-12-15 from 10:00 to 11:00 (recurring: false)
```

Note that text/* attachment bodies are not included in the `text` output
format.

## Usage

```
Usage:
  mailfinder [options] OutputFile

version 0.0.21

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
             -m 'Re: Friday' -r "fire.*safety" -t "text"  OutputFile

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
  -H, --headers      search email From, To, Cc, Subject and MessageID headers
  -k, --dontskip     don't skip email parsing errors
  -O, --onlyheaders  don't search bodies or text/* attachments
      --datefrom=    inclusive date from which to search (2006-01-02 format)
      --dateto=      inclusive date to which to search (2006-01-02 format)
  -w, --workers=     number of worker goroutines (default: 8)
  -t, --outputtype=  output type (mbox, summary, text, console or index) (default: mbox)

Help Options:
  -h, --help         Show this help message

Arguments:
  OutputFile:        single output file (must not already exist) or - for stdout

```

## Notes

This program uses:

* [github.com/rorycl/letters](https://github.com/rorycl/letters), which
  offers good language support and the ability to search text*
  content-type inline and attached files.

* [mailboxoperator](https://github.com/rorycl/mailboxoperator) for
  concurrent parsing of mailboxes including those in maildir format and
  mbox format mailboxes in uncompressed, xz, gzip and bzip2 compressed
  formats.

## License

This project is licensed under the [MIT Licence](LICENCE).
