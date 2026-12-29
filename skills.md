---
name: mailfinder
description: > 
    Searches maildir and mbox formatted email boxes to find relevant
    matches to verbatim search strings or golang regular expressions in
    the email header, body or text/* inline or attachment parts.
    Searches can use increasingly more verbose output options to
    identify, and optionally save, emails of interest.

    Use when the user asks to "search my email".
    Needs access to email mboxes or maildirs.
---

# Email searcher

The `mailfinder` binary has the following options:

```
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

Note that the `regex` and `matcher` search expressions operate as chains
of logical AND expressions. For OR operations use golang regexp pipe
operators with the `-r`/`--regex` flag, such as `-r '(this|that)'`.

Searches are made of the email headers, text/enriched and html bodies
and text/* content type attachments. Note that `console`, `index` and
`text` summaries do not show attachment contents where matches may have
occurred. These emails need to be saved to mbox format for further
investigation with ancillary tools such as `munpack`.

When asked to search for email, given a search phrase or phrases, or golang regular
expression:

1. Use the user's instructions or user's environment or system search
   tools to locate the maildir or mbox mailboxes to be searched.

2. Use the `mailfinder` binary to retrieve information using the
   `summary` format output type to receive a summary of number of emails
   by year/month to help narrow down a search, such as:

   `mailfinder --headers -b 1.mbox -b 2.mbox -r "fire.*safety" -t "summary" -`

   Output may be similar to:

   ```
   202301 : 0
   202302 : 9
   202303 : 3
   202309 : 1
   202310 : 0
   202311 : 0
   ```

3. Use `mailfinder` to retrieve information using the `index` format
   output type and a more restrictive set of search criteria output, such as:

   ```
   mailfinder --headers -b 1.mbox -b 2.mbox \
               --datefrom=2023-02-01 --dateto=2023-10-01 \
               -r "fire.*safety" -t "index" -
   ```

   `index` formatted output is listed in datetime ascending order and
   notes the `Message-ID` and includes the `In-Reply-To` and
   `References` where applicable, to allow for threading reconstruction
   to be performed.

   Output is similar to:
   ```
   2026-12-19T12:15:19Z
      From        : "Rumple Stiltskin" <7895@testingtesting.net>
      To          : <7895032@gmail.com>
      Subject     : Test email no. 2
      ID          : ayZ1VgZgFK_EnS9Q@testingtesting.net
      Attachments : [0] test_file_1.pdf (attachment application/pdf)
                    [1] calendar invitation: Report Handover - 2026-12-15 from 10:00 to 11:00
   ```

4. On user confirmation that listed emails are of interest, read the
   full header and body text, with attachment file names, using the
   `text` format output type and message ids to retrieve only the 
   emails of interest.

   This format output email headers and bodies, together with a listing
   of attachments (including a simple summary of calendar invitations)
   in plain text format. This provides a plain text version of the email
   body from either the text content or enriched text or html converted
   to text.

   Example:
   ```
   mailfinder -b 1.mbox -b 2.mbox --messageid \
              -r 'ayZ1VgZgFK_EnS9Q@testingtesting.net|CAPQX7QTZxw...hdrQ@mail.gmail.com' \
              -t "text" -
   ```

   `text` format output is listed in datetime ascending order and has
   the same header and attachment information as the `index` format.

5. On user request to save emails, use the `mbox` format option to save
   the found emails to an RFC 822 mbox-formatted mailbox. Note that
   mbox format output is not necessarily ordered in date format due to
   the maildir/mbox readers running in independent goroutines.
   Saving to `mbox` format should normally be done to file rather than
   stdout.
   mbox operations are provided by github.com/ProtonMail/go-mbox.

Rules:

- Prefer initial use of `summary` outputtype to investigate matches by
  year/month to narrow down searches.
- Prefer the use of the `index` outputtype to reduce the output produced
  by the program for subsequent processing, to reduce the amount of
  information provided by this program.
- Use the `datefrom` and `dateto` options where possible to reduce the
  number of emails reported by `mailfinder`, or use the `--messageid`
  flag. To retrieve several emails by Message-IDs use the `regex` option
  with pipe(s) as noted above to return the emails required.
- Do not increase the number of workers to more than the number of
  mailboxes (mbox or maildir) being searched. Increasing the workers to
  more than 8 has not shown much performance improvement in any event.
- For very large mailboxes with considerable body content note that this
  program stores the `summary`, `console`, `index` and `text` output
  formats in memory and `text` output may consume 10KB per email (as a
  rule of thumb). Consider that 100k email formatted in `text` format
  may consume around 1GB of memory and only choose sets of emails
  appropriate to the user's use case, or make searches in appropriate
  batches.
- Ask the user to identify mailboxes to search, to confirm which emails
  are of interest before further investigation, and what to do with the
  found emails, such as reading the text format output or saving to an
  mbox.
- Check with the user if their mail program can import emails saved to
  mbox format if they have selected this option. For example,
  Thunderbird needs an extension to import mbox mailboxes. Mutt can read
  mboxes. Apple mail can import inboxes. Gmail does not natively support
  the import of mbox format mailboxes (although Google "takeout" can
  provide email in mbox format).
