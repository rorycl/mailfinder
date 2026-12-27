package sorter

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/rorycl/letters/email"
)

type testSummarizer struct {
	count int
}

func (ts testSummarizer) Summarize(email *email.Email) (string, error) {
	ts.count += 1
	return fmt.Sprintf("%d", ts.count), nil
}

var testEmail *email.Email = &email.Email{
	Headers: email.Headers{
		Date: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	},
}

func TestSorter(t *testing.T) {

	var sb strings.Builder
	ns, err := NewSorter(testSummarizer{}, &sb)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		err := ns.Add(testEmail, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	err = ns.Flush()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sb.String(), "111"; got != want {
		t.Errorf("got %s want %s", got, want)
	}
}
