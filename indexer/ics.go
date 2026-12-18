package indexer

import (
	"errors"
	"fmt"
	"io"
	"time"

	ics "github.com/arran4/golang-ical"
)

var CalendarDefaultTimeLocation string = "Europe/London"

type CalendarEvent struct {
	Summary     string
	Start       time.Time
	End         time.Time
	Description string
	Organizer   string
}

func (ce *CalendarEvent) String() string {
	return fmt.Sprintf(
		"%s - %s to %s",
		ce.Summary,
		ce.Start.Format("2006-01-02 15:04"),
		ce.End.Format("15:04"),
	)
}

func NewCalendarEvent(r io.Reader) (*CalendarEvent, error) {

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

	getVal := func(prop *ics.IANAProperty) string {
		if prop == nil {
			return ""
		}
		return prop.Value
	}

	// Only process the first event.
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

		return &CalendarEvent{
			Summary:     summary,
			Start:       start,
			End:         end,
			Description: description,
			Organizer:   organizer,
		}, nil

	}
	return nil, errors.New("no valid calendar entry found")
}
