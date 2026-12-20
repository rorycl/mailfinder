package indexer

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Microsoft
var vCal1 string = `BEGIN:VCALENDAR
METHOD:REQUEST
PRODID:Microsoft Exchange Server 2010
VERSION:2.0
BEGIN:VTIMEZONE
TZID:GMT Standard Time
BEGIN:STANDARD
DTSTART:16010101T020000
TZOFFSETFROM:+0100
TZOFFSETTO:+0000
RRULE:FREQ=YEARLY;INTERVAL=1;BYDAY=-1SU;BYMONTH=10
END:STANDARD
BEGIN:DAYLIGHT
DTSTART:16010101T010000
TZOFFSETFROM:+0000
TZOFFSETTO:+0100
RRULE:FREQ=YEARLY;INTERVAL=1;BYDAY=-1SU;BYMONTH=3
END:DAYLIGHT
END:VTIMEZONE
BEGIN:VEVENT
ORGANIZER;CN=Ruth Abcdefghi:mailto:Ruth@yyyyyyyyyyyyyyy.co.uk
ATTENDEE;ROLE=REQ-PARTICIPANT;PARTSTAT=NEEDS-ACTION;RSVP=TRUE;CN=test@xxxxx
 xxxxxxxxx.net:mailto:test@xxxxxxxxxxxxxx.net
DESCRIPTION;LANGUAGE=en-US:\n____Teams Meeting___\n
UID:040000008200E00074C5B7101A82E00800000000F210EB4D7389DD01000000000000000
 010000000070D1B44F465F44DA09BB58609272D8A
SUMMARY;LANGUAGE=en-US:Report Handover
DTSTART;TZID=GMT Standard Time:20261215T100000
DTEND;TZID=GMT Standard Time:20261215T110000
CLASS:PUBLIC
PRIORITY:5
DTSTAMP:20261214T140032Z
TRANSP:OPAQUE
STATUS:CONFIRMED
SEQUENCE:2
LOCATION;LANGUAGE=en-US:Microsoft Teams Meeting
X-MICROSOFT-CDO-APPT-SEQUENCE:2
X-MICROSOFT-CDO-OWNERAPPTID:2125224681
X-MICROSOFT-CDO-BUSYSTATUS:TENTATIVE
X-MICROSOFT-CDO-INTENDEDSTATUS:BUSY
X-MICROSOFT-CDO-ALLDAYEVENT:FALSE
X-MICROSOFT-CDO-IMPORTANCE:1
X-MICROSOFT-CDO-INSTTYPE:0
X-MICROSOFT-ONLINEMEETINGINFORMATION:{"OnlineMeetingChannelId":null\,"Onlin
 eMeetingProvider":3}
X-MICROSOFT-DONOTFORWARDMEETING:FALSE
X-MICROSOFT-DISALLOW-COUNTER:FALSE
X-MICROSOFT-REQUESTEDATTENDANCEMODE:DEFAULT
X-MICROSOFT-ISRESPONSEREQUESTED:TRUE
X-MICROSOFT-LOCATIONDISPLAYNAME:Microsoft Teams Meeting
X-MICROSOFT-LOCATIONSOURCE:None
X-MICROSOFT-LOCATIONS:[{"DisplayName":"Microsoft Teams Meeting"\,"LocationA
 nnotation":""\,"LocationUri":""\,"LocationStreet":""\,"LocationCity":""\,"
 LocationState":""\,"LocationCountry":""\,"LocationPostalCode":""\,"Locatio
 nFullAddress":""}]
BEGIN:VALARM
DESCRIPTION:REMINDER
TRIGGER;RELATED=START:-PT15M
ACTION:DISPLAY
END:VALARM
END:VEVENT
END:VCALENDAR
`

// Google
var vCal2 string = `BEGIN:VCALENDAR
PRODID:-//Google Inc//Google Calendar 70.9054//EN
VERSION:2.0
CALSCALE:GREGORIAN
METHOD:REQUEST
BEGIN:VTIMEZONE
TZID:Europe/London
X-LIC-LOCATION:Europe/London
BEGIN:DAYLIGHT
TZOFFSETFROM:+0000
TZOFFSETTO:+0100
TZNAME:GMT+1
DTSTART:19700329T010000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU
END:DAYLIGHT
BEGIN:STANDARD
TZOFFSETFROM:+0100
TZOFFSETTO:+0000
TZNAME:GMT
DTSTART:19701025T020000
RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
END:STANDARD
END:VTIMEZONE
BEGIN:VEVENT
DTSTART;TZID=Europe/London:20261215T210000
DTEND;TZID=Europe/London:20261215T220000
DTSTAMP:20261218T213832Z
ORGANIZER;CN=Test xxxxxxxxxxxxxx:mailto:test222@gmail.com
UID:0i95hpjuebcdpn50ecvqtdb110@google.com
ATTENDEE;CUTYPE=INDIVIDUAL;ROLE=REQ-PARTICIPANT;PARTSTAT=NEEDS-ACTION;RSVP=
 TRUE;CN=test222@campbell-lange.net;X-NUM-GUESTS=0:mailto:test222@campbell-lange.n
 et
ATTENDEE;CUTYPE=INDIVIDUAL;ROLE=REQ-PARTICIPANT;PARTSTAT=ACCEPTED;RSVP=TRUE
 ;CN=Test xxxxxxxxxxxxxx;X-NUM-GUESTS=0:mailto:test222@gmail.com
X-GOOGLE-CONFERENCE:https://meet.google.com/dux-krxr-xxx
X-MICROSOFT-CDO-OWNERAPPTID:-814929999
INVITATION-TOKEN:-814924170
CREATED:20261218T213829Z
DESCRIPTION:-::~:~::~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~
 :~:~:~:~:~:~:~:~::~:~::-\nJoin with Google Meet: https://meet.google.com/du
 x-krxr-xxx\n\nLearn more about Meet at: https://support.google.com/a/users/
 answer/9282720\n\nPlease do not edit this section.\n-::~:~::~:~:~:~:~:~:~:~
 :~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~:~::~:~::-
LAST-MODIFIED:20261218T213830Z
LOCATION:https://meet.google.com/dux-krxr-kzt
SEQUENCE:0
STATUS:CONFIRMED
SUMMARY:Test
TRANSP:OPAQUE
GUEST-CANNOT-INVITE-OTHERS:FALSE
BEGIN:VALARM
ACTION:DISPLAY
DESCRIPTION:This is an event reminder
TRIGGER:-P0DT0H30M0S
END:VALARM
END:VEVENT
END:VCALENDAR
`

func TestCalRead(t *testing.T) {

	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		calString string
		start     time.Time
		end       time.Time
		summary   string
	}{
		{
			calString: vCal1,
			start:     time.Date(2026, 12, 15, 10, 0, 0, 0, london),
			end:       time.Date(2026, 12, 15, 11, 0, 0, 0, london),
			summary:   "Report Handover",
		},
		{
			calString: vCal2,
			start:     time.Date(2026, 12, 15, 21, 0, 0, 0, london),
			end:       time.Date(2026, 12, 15, 22, 0, 0, 0, london),
			summary:   "Test",
		},
	}

	for ii, tt := range tests {

		t.Run(fmt.Sprintf("test_%d", ii), func(t *testing.T) {
			sr := strings.NewReader(tt.calString)
			cal, err := NewCalendarEvent(sr)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := cal.Start, tt.start; !want.Equal(got) {
				t.Errorf("start got %v != want %v", got, want)
			}
			if got, want := cal.End, tt.end; !want.Equal(got) {
				t.Errorf("end got %v != want %v", got, want)
			}
			if got, want := cal.Summary, tt.summary; got != want {
				t.Errorf("summary got %v != want %v", got, want)
			}
		})
	}
}

func TestCalPrint(t *testing.T) {

	sr := strings.NewReader(vCal1)
	cal, err := NewCalendarEvent(sr)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprintf("%s", cal), "Report Handover - 2026-12-15 from 10:00 to 11:00"; got != want {
		t.Errorf("got %s want %s", got, want)
	}
}
