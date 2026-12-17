package backend

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

const tzidICS = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:test-tzid\r\n" +
	"DTSTART;TZID=Europe/Berlin:20251225T100000\r\nDTEND;TZID=Europe/Berlin:20251225T110000\r\n" +
	"SUMMARY:Timed\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

const utcICS = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:test-utc\r\n" +
	"DTSTART:20251225T100000Z\r\nDTEND:20251225T110000Z\r\n" +
	"SUMMARY:UTC\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

// Recurring all-day master with one tz-less RECURRENCE-ID override.
const recurringAllDayICS = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\n" +
	"BEGIN:VEVENT\r\nUID:test-rec\r\nDTSTAMP:20251101T000000Z\r\nDTSTART;VALUE=DATE:20251201\r\nDTEND;VALUE=DATE:20251202\r\n" +
	"RRULE:FREQ=DAILY;COUNT=5\r\nSUMMARY:Daily\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:test-rec\r\nDTSTAMP:20251101T000000Z\r\nRECURRENCE-ID;VALUE=DATE:20251203\r\n" +
	"DTSTART;VALUE=DATE:20251204\r\nDTEND;VALUE=DATE:20251205\r\nSUMMARY:Daily (moved)\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func insertParsed(t *testing.T, store *Store, calID, id, ics string) {
	t.Helper()
	parsed, err := ParseCalendarObject(ics)
	if err != nil {
		t.Fatalf("parse %s: %v", id, err)
	}
	ev := parsed.Master
	ev.ID, ev.CalendarID, ev.ETag, ev.Href = id, calID, "e", "/"+id
	err = store.WithTx(func(tx *sql.Tx) error {
		if err := store.UpsertEventTx(tx, ev); err != nil {
			return err
		}
		for _, ov := range parsed.Overrides {
			if err := store.UpsertOverrideTx(tx, id, ov.RecurrenceIDUnix, ov.ICSBlob); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("insert %s: %v", id, err)
	}
}

// TestReanchorTZLessEvents: after the configured zone changes, all-day rows
// and tz-less override keys move to the new zone's midnight; TZID and UTC
// rows do not move; a second pass is a no-op.
func TestReanchorTZLessEvents(t *testing.T) {
	hk, err := time.LoadLocation("Asia/Hong_Kong")
	if err != nil {
		t.Skipf("tz data unavailable: %v", err)
	}
	la, _ := time.LoadLocation("America/Los_Angeles")

	store := newTestStore(t)
	_, calID := seedGoogleSource(t, store, "https://cal.example/g1")

	// Ingest while the display zone is Hong Kong (the trip)
	SetConfiguredTimezone("Asia/Hong_Kong")
	t.Cleanup(func() { SetConfiguredTimezone("") })
	insertParsed(t, store, calID, "ev-allday", strings.ReplaceAll(allDayICS, "test-allday", "allday"))
	insertParsed(t, store, calID, "ev-tzid", tzidICS)
	insertParsed(t, store, calID, "ev-utc", utcICS)
	insertParsed(t, store, calID, "ev-rec", recurringAllDayICS)

	before := map[string]*Event{}
	for _, id := range []string{"ev-allday", "ev-tzid", "ev-utc", "ev-rec"} {
		ev, err := store.GetEvent(id)
		if err != nil {
			t.Fatal(err)
		}
		before[id] = ev
	}
	if before["ev-allday"].DTStartUnix != time.Date(2026, 1, 18, 0, 0, 0, 0, hk).Unix() {
		t.Fatalf("precondition: all-day not anchored to HK midnight")
	}

	// Back home: zone becomes Los Angeles
	SetConfiguredTimezone("America/Los_Angeles")
	n, err := store.ReanchorTZLessEvents()
	if err != nil {
		t.Fatalf("reanchor: %v", err)
	}
	if n != 2 {
		t.Fatalf("changed = %d, want 2 (all-day + recurring all-day)", n)
	}

	allDay, _ := store.GetEvent("ev-allday")
	if allDay.DTStartUnix != time.Date(2026, 1, 18, 0, 0, 0, 0, la).Unix() ||
		allDay.DTEndUnix != time.Date(2026, 1, 19, 0, 0, 0, 0, la).Unix() {
		t.Fatalf("all-day not re-anchored to LA: %s → %s",
			time.Unix(allDay.DTStartUnix, 0).In(la), time.Unix(allDay.DTEndUnix, 0).In(la))
	}
	for _, id := range []string{"ev-tzid", "ev-utc"} {
		after, _ := store.GetEvent(id)
		if after.DTStartUnix != before[id].DTStartUnix || after.DTEndUnix != before[id].DTEndUnix {
			t.Fatalf("%s moved although it carries its own zone", id)
		}
	}

	ovs, err := store.ListOverrides("ev-rec")
	if err != nil || len(ovs) != 1 {
		t.Fatalf("overrides = %v, %v", ovs, err)
	}
	if ovs[0].RecurrenceIDUnix != time.Date(2025, 12, 3, 0, 0, 0, 0, la).Unix() {
		t.Fatalf("override key = %s, want LA midnight 2025-12-03", time.Unix(ovs[0].RecurrenceIDUnix, 0).In(la))
	}

	again, err := store.ReanchorTZLessEvents()
	if err != nil || again != 0 {
		t.Fatalf("second pass changed %d rows (%v), want 0", again, err)
	}
}
