package format

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rorycl/letters"
)

var consoleWant string = `
2026-12-19T12:15:19Z|"Rumple Stiltskin" <7895@testingtesting.net>|<7895032@gmail.com>|Test email no. 2|ayZ1VgZgFK_EnS9Q@testingtesting.net
2026-12-19T12:14:22Z|"Rumple Stiltskin" <7895@testingtesting.net>|<7895032@gmail.com>|Test email|ayZ1HrVXoI5uZ0Wm@testingtesting.net
`

var indexWant string = `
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
`

var textWant string = `
Date        : 2026-12-19T12:15:19Z
From        : "Rumple Stiltskin" <7895@testingtesting.net>
To          : <7895032@gmail.com>
Subject     : Test email no. 2
ID          : ayZ1VgZgFK_EnS9Q@testingtesting.net

This test email includes:

An ics file
A test pdf

Attachments : [0] test_file_1.pdf (attachment application/pdf)
              [1] calendar invitation:
                  * Report Handover - 2026-12-15 from 10:00 to 11:00 (recurring: false)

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
`

func TestFormat(t *testing.T) {

	tests := []struct {
		formatType string
		want       string
	}{
		{"console", consoleWant},
		{"index", indexWant},
		{"text", textWant},
	}

	testEmails := []string{"testdata/t2.eml", "testdata/t1.eml"}

	for ii, tt := range tests {
		t.Run(fmt.Sprintf("test_%d", ii), func(t *testing.T) {

			var sb strings.Builder

			format, err := NewFormat(tt.formatType)
			if err != nil {
				t.Fatal(err)
			}

			for _, file := range testEmails {

				f, err := os.Open(file)
				if err != nil {
					t.Fatalf("error opening %s: %v", file, err)
				}

				p := letters.NewParser()
				parsedEmail, err := p.Parse(f)
				if err != nil {
					t.Fatalf("error parsing %s: %v", file, err)
				}

				summary, err := format.Summarize(parsedEmail)
				if err != nil {
					t.Fatal(err)
				}

				_, err = sb.WriteString(summary)
				if err != nil {
					t.Fatal(err)
				}
			}

			got, want := strings.TrimSpace(sb.String()), strings.TrimSpace(tt.want)
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("%s mismatch (-want +got):\n%s", tt.formatType, diff)
			}
		})
	}

}
