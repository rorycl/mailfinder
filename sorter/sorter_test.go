package sorter

import (
	"os"
	"strings"
	"testing"

	"github.com/rorycl/letters"
)

var want string = `
2026-12-19T12:14|Test email
2026-12-19T12:15|Test email no. 2
`

var tpl = `{{- .Headers.Date.Format "2006-01-02T15:04" }}|{{- .Headers.Subject }}
`

func TestSorter(t *testing.T) {

	so, err := NewSorter(&tpl)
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

		err = so.Add(parsedEmail)
		if err != nil {
			t.Fatal(err)
		}
	}

	if got, want := strings.TrimSpace(so.String()), strings.TrimSpace(want); got != want {
		t.Errorf("\ngot\n%s\nwant\n%s\n", got, want)
	}

}
