package calendar

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// CalendarDefaultTimeLocation is the default location for non-timezone calendar
// entries.
var CalendarDefaultTimeLocation string = "Europe/London"

// CalendarEvent is a very simplified calendar event.
type CalendarEvent struct {
	Summary     string
	Start       time.Time
	End         time.Time
	Description string
	Organizer   string
	Recurring   bool
}

// CalendarEvents is a slice of CalendarEvent
type CalendarEvents []CalendarEvent

// String is a string representation of a calendar for printing.
func (ce CalendarEvent) String() string {
	return fmt.Sprintf(
		"%s - %s to %s (recurring: %t)",
		ce.Summary,
		ce.Start.Format("2006-01-02 from 15:04"),
		ce.End.Format("15:04"),
		ce.Recurring,
	)
}

// String is a string representation of CalendarEvents
func (ce CalendarEvents) String() string {
	var sb strings.Builder
	for i, c := range ce {
		if i > 0 {
			_, _ = sb.WriteString("\n")
		}
		_, _ = sb.WriteString(c.String())
	}
	return sb.String()
}

// NewCalendarEvent wraps the golang-ical parser to return a CalendarEvent.
func NewCalendarEvents(r io.Reader) (CalendarEvents, error) {

	defaultTime, err := time.LoadLocation(CalendarDefaultTimeLocation)
	if err != nil {
		return nil, err
	}

	cal, err := ics.ParseCalendarWithOptions(
		r,
		ics.WithWindowsTimezoneMapping(),
		ics.WithFallbackLocation(defaultTime),
	)
	if err != nil {
		return nil, fmt.Errorf("calendar parse error: %w", err)
	}

	if len(cal.Events()) < 1 {
		return nil, errors.New("no events found")
	}

	getVal := func(prop *ics.IANAProperty) string {
		if prop == nil {
			return ""
		}
		return prop.Value
	}

	cEvents := CalendarEvents{}

	for _, event := range cal.Events() {

		start, err := event.GetStartAt()
		if err != nil {
			return nil, fmt.Errorf("calendar start error: %w", err)
		}
		var end time.Time
		if event.GetProperty(ics.ComponentPropertyDtEnd) != nil {
			var err error
			end, err = event.GetEndAt()
			if err != nil {
				return nil, fmt.Errorf("calendar end error: %w", err)
			}
		}
		summary := getVal(event.GetProperty(ics.ComponentPropertySummary))
		description := getVal(event.GetProperty(ics.ComponentPropertyDescription))
		organizer := getVal(event.GetProperty(ics.ComponentPropertyOrganizer))
		recurring := func() bool {
			if getVal(event.GetProperty(ics.ComponentPropertyRrule)) == "" {
				return false
			}
			return true
		}()

		cEvents = append(cEvents, CalendarEvent{
			Summary:     summary,
			Start:       start,
			End:         end,
			Description: description,
			Organizer:   organizer,
			Recurring:   recurring,
		})

	}
	return cEvents, nil

}
