package mbox

import (
	"fmt"
	"io"

	"github.com/rorycl/letters/email"

	protonMbox "github.com/ProtonMail/go-mbox"
)

// MboxWriter wraps a protonMbox.Writer
type MboxWriter struct {
	Writer *protonMbox.Writer
	ids    map[string]struct{}
}

// NewMboxWriter wraps a proton mbox writer with an id uniqueness checker.
func NewMboxWriter(w io.Writer) (*MboxWriter, error) {
	m := &MboxWriter{
		Writer: protonMbox.NewWriter(w),
		ids:    map[string]struct{}{},
	}
	return m, nil
}

// Add creates an mbox entry with the email From, Date and messageId and
// contents (as an io.Reader). See protonMbox.CreateMessage for more
// detail.
func (m *MboxWriter) Add(e *email.Email, r io.Reader) error {
	w, err := m.Writer.CreateMessage(e.Headers.From[0].String(), e.Headers.Date)
	if err != nil {
		return fmt.Errorf("mboxwriter create error: %w", err)
	}
	_, err = io.Copy(w, r)
	if err != nil {
		return fmt.Errorf("mboxwriter write error: %w", err)
	}
	return nil
}

// Close calls protonMbox.Close()
func (m *MboxWriter) Flush() error {
	return m.Writer.Close()
}
