package indexer

import (
	"fmt"
	"os"
	"testing"

	"github.com/rorycl/letters"
)

var want string = ""

func TestIndexer(t *testing.T) {

	im, err := NewIndexMapper()
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{"testdata/t3.eml", "testdata/t2.eml", "testdata/t1.eml", "testdata/t4.eml"} {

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
		im.Add(parsedEmail)
	}

	fmt.Printf("%s", *im)
	// if got, want := fmt.Sprintf("%s", im), want; got != want {
	// 	t.Errorf("\ngot\n%s\nwant\n%s\n", got, want)
	// }

}
