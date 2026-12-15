package backend

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-ical"
)

// tzLessEventRow is the subset of an events row the re-anchor needs.
type tzLessEventRow struct {
	id      string
	icsBlob string
}

// ReanchorTZLessEvents re-derives dtstart/dtend (and tz-less RECURRENCE-ID
// keys) for every all-day or floating event from its stored ICS blob using
// the current configured display zone, so a zone change does not leave old
// rows anchored to the previous zone's midnight.
//
// Stored instants are only valid for the zone that was configured when the
// row was ingested; incremental sync never re-translates unchanged events,
// so a user who travels (display zone follows the system) comes back to
// all-day events drawn across two days. Re-parsing with the same parser the
// sync path uses makes the rows identical to a fresh sync. UTC (Z) times also
// carry no tz_name; re-parsing them is a no-op. Returns the number of events
// whose anchors moved.
func (s *Store) ReanchorTZLessEvents() (int, error) {
	rows, err := s.listTZLessEvents()
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}

	changed := 0
	err = s.WithTx(func(tx *sql.Tx) error {
		for _, row := range rows {
			moved, rerr := s.reanchorEventTx(tx, row)
			if rerr != nil {
				return rerr
			}
			if moved {
				changed++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return changed, nil
}

func (s *Store) listTZLessEvents() ([]tzLessEventRow, error) {
	rows, err := s.DB().Query(`
		SELECT id, ics_blob FROM events
		WHERE is_all_day = 1 OR tz_name IS NULL OR tz_name = ''`)
	if err != nil {
		return nil, fmt.Errorf("list tz-less events: %w", err)
	}
	defer rows.Close()
	var out []tzLessEventRow
	for rows.Next() {
		var r tzLessEventRow
		if err := rows.Scan(&r.id, &r.icsBlob); err != nil {
			return nil, fmt.Errorf("scan tz-less event: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// reanchorEventTx re-parses one event and rewrites whatever moved: the
// master's dtstart/dtend, each override's RECURRENCE-ID key, and the
// pending alarms derived from them. Reports whether anything changed.
func (s *Store) reanchorEventTx(tx *sql.Tx, row tzLessEventRow) (bool, error) {
	parsed, err := ParseCalendarObject(row.icsBlob)
	if err != nil {
		// A blob the parser rejects today was never expandable; leave it.
		return false, nil
	}

	moved := false
	res, err := tx.Exec(`
		UPDATE events SET dtstart_unix = ?, dtend_unix = ?
		WHERE id = ? AND (dtstart_unix != ? OR dtend_unix != ?)`,
		parsed.Master.DTStartUnix, parsed.Master.DTEndUnix,
		row.id, parsed.Master.DTStartUnix, parsed.Master.DTEndUnix)
	if err != nil {
		return false, fmt.Errorf("reanchor event %s: %w", row.id, err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		moved = true
	}

	overrides, err := s.ListOverrides(row.id)
	if err != nil {
		return false, err
	}
	rekeyed, err := reanchorOverridesTx(tx, row.id, overrides)
	if err != nil {
		return false, err
	}
	if rekeyed {
		moved = true
	}
	if !moved {
		return false, nil
	}

	// Alarms are derived from the anchors; recompute the near-term ones so
	// an all-day reminder fires at the right local time (same window and
	// helpers as the sync path).
	ev, err := s.getEventTx(tx, row.id)
	if err != nil {
		return false, err
	}
	fresh, err := s.ListOverrides(row.id)
	if err != nil {
		return false, err
	}
	now := time.Now()
	instances, err := ExpandInRange(ev, fresh, now, now.Add(7*24*time.Hour))
	if err != nil {
		return true, nil // anchors are fixed; alarms refresh on the next sync
	}
	alarms, err := ExtractAlarms(ev, fresh, instances)
	if err != nil {
		return true, nil
	}
	for _, a := range alarms {
		if err := s.UpsertAlarmTx(tx, a); err != nil {
			return false, err
		}
	}
	return true, nil
}

// reanchorOverridesTx re-keys overrides whose tz-less RECURRENCE-ID now
// resolves to a different instant. The key is the primary key, so a moved
// override is deleted and re-inserted.
func reanchorOverridesTx(tx *sql.Tx, eventID string, overrides []EventOverride) (bool, error) {
	moved := false
	for _, ov := range overrides {
		dec := ical.NewDecoder(strings.NewReader(ov.ICSBlob))
		cal, err := dec.Decode()
		if err != nil {
			continue
		}
		normalizeTZIDs(cal.Component)
		events := cal.Events()
		if len(events) == 0 {
			continue
		}
		rebuilt, err := buildOverride(&events[0])
		if err != nil || rebuilt.RecurrenceIDUnix == ov.RecurrenceIDUnix {
			continue
		}
		if _, err := tx.Exec(
			`DELETE FROM event_recurrence_overrides WHERE event_id = ? AND recurrence_id_unix = ?`,
			eventID, ov.RecurrenceIDUnix); err != nil {
			return false, fmt.Errorf("drop moved override: %w", err)
		}
		if _, err := tx.Exec(`
			INSERT INTO event_recurrence_overrides (event_id, recurrence_id_unix, ics_blob)
			VALUES (?, ?, ?)
			ON CONFLICT(event_id, recurrence_id_unix) DO UPDATE SET ics_blob = excluded.ics_blob`,
			eventID, rebuilt.RecurrenceIDUnix, ov.ICSBlob); err != nil {
			return false, fmt.Errorf("re-key override: %w", err)
		}
		moved = true
	}
	return moved, nil
}

// getEventTx reads one event inside the transaction (GetEvent uses the
// pool and would not see the uncommitted update).
func (s *Store) getEventTx(tx *sql.Tx, id string) (Event, error) {
	var ev Event
	var isAllDay int
	err := tx.QueryRow(`
		SELECT id, calendar_id, uid, summary, dtstart_unix, dtend_unix, is_all_day,
		       COALESCE(tz_name, ''), COALESCE(rrule_text, ''), ics_blob
		FROM events WHERE id = ?`, id).Scan(
		&ev.ID, &ev.CalendarID, &ev.UID, &ev.Summary, &ev.DTStartUnix, &ev.DTEndUnix, &isAllDay,
		&ev.TZName, &ev.RRuleText, &ev.ICSBlob)
	if err != nil {
		return Event{}, fmt.Errorf("read event %s: %w", id, err)
	}
	ev.IsAllDay = isAllDay != 0
	return ev, nil
}
