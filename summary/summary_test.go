package summary

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/rorycl/letters/email"
)

var testEmail *email.Email = &email.Email{
	Headers: email.Headers{
		Date: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
	},
}

var want = `
202702 : 1
202703 : 1
202704 : 1
`

func TestSummary(t *testing.T) {
	var sb strings.Builder
	su := NewSummary(&sb)
	fmt.Println(int(testEmail.Headers.Date.Month()))
	for range 3 {
		testEmail.Headers.Date = testEmail.Headers.Date.AddDate(0, 1, 0)
		err := su.Add(testEmail, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	err := su.Flush()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(sb.String()), strings.TrimSpace(want); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
