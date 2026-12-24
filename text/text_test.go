package text

import (
	"os"
	"strings"
	"testing"

	"github.com/rorycl/letters"
)

var want string = `
Date        : 2026-12-19T12:14:22 GMT
Subject     : Test email
From        : "Rumple Stiltskin" <7895@testingtesting.net>
To          : <7895032@gmail.com>
ID          : ayZ1HrVXoI5uZ0Wm@testingtesting.net

This test email includes:

A test pdf
An attached image (not inline)
And an ics file

Attachments :
[0] test_image.png (attachment image/png)
[1] test_file_1.pdf (attachment application/pdf)
[2] calendar invitation: Report Handover - 2026-12-15 from 10:00 to 11:00

Date        : 2026-12-19T12:15:19 GMT
Subject     : Test email no. 2
From        : "Rumple Stiltskin" <7895@testingtesting.net>
To          : <7895032@gmail.com>
ID          : ayZ1VgZgFK_EnS9Q@testingtesting.net

This test email includes:

An ics file
A test pdf

Attachments :
[0] test_file_1.pdf (attachment application/pdf)
[1] calendar invitation: Report Handover - 2026-12-15 from 10:00 to 11:00
`

func TestTexter(t *testing.T) {

	im, err := NewTextSorter()
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{"testdata/t2.eml", "testdata/t1.eml"} {

		f, err := os.Open(file)
		if err != nil {
			t.Fatalf("error opening %s: %v", file, err)
		}
		p := letters.NewParser()
		parsedEmail, err := p.Parse(f)
		if err != nil {
			t.Fatalf("error parsing %s: %v", file, err)
		}

		/* uncomment to inspect files
		for ii, data := range parsedEmail.Files {
			fmt.Printf("%d %s %s %s\n", ii, data.FileType, data.ContentInfo.Disposition, data.ContentInfo.Type)
		}
		*/
		err = im.Add(parsedEmail)
		if err != nil {
			t.Fatal(err)
		}
	}

	if got, want := strings.TrimSpace(im.String()), strings.TrimSpace(want); got != want {
		t.Errorf("\ngot\n%s\nwant\n%s\n", got, want)
	}

}
