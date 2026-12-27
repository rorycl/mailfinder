package mbox

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/rorycl/letters"
)

func TestMboxWriter(t *testing.T) {

	file, err := os.CreateTemp("", "mboxtest_*.mbox")
	if err != nil {
		t.Fatal(err)
	}

	// comment this out to check the mbox
	t.Cleanup(func() {
		err := os.Remove(file.Name())
		if err != nil {
			t.Fatal(err)
		}
	})

	m, err := NewMboxWriter(file)
	if err != nil {
		t.Fatal(err)
	}

	for ii, ff := range []string{"../testdata/test_enriched.eml", "../testdata/test_html.eml", "../testdata/test_txt.eml"} {

		file, err := os.Open(ff)
		if err != nil {
			t.Fatalf("file %d open error %v", ii, err)
		}
		defer func() {
			_ = file.Close()
		}()

		buf := &bytes.Buffer{}
		tee := io.TeeReader(file, buf)

		parser := letters.NewParser()
		email, err := parser.Parse(tee)
		if err != nil {
			t.Fatalf("file %d parse error %v", ii, err)
		}

		if err = m.Add(email, file); err != nil {
			t.Fatalf("file %d add error %v", ii, err)
		}
	}

	err = m.Flush()
	if err != nil {
		t.Fatalf("flush error %v", err)
	}

}
