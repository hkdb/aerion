package backend

import (
	"testing"

	"github.com/hkdb/aerion/internal/carddav"
	"github.com/hkdb/aerion/internal/contact"
	coreapi "github.com/hkdb/aerion/internal/core/api/v1"
)

// Regression for issue #278: the "All" view (SourceID == "") must include
// contacts that have no email address. It previously routed through the
// email-keyed Search, which silently dropped phone-only / email-less records.
func TestAPI_ListContacts_AllIncludesEmaillessRecords(t *testing.T) {
	api, local, _ := setupAPI(t)

	// Phone-only contact — no email at all.
	rec := &contact.Record{
		ID:     "rec-phone-only",
		Source: "local",
		Kind:   "manual",
		Fn:     "Phone Only Pat",
		Phones: []contact.RecordPhone{{Number: "+1-555-9999"}},
	}
	if err := local.UpsertRecord(rec); err != nil {
		t.Fatalf("seed email-less record: %v", err)
	}
	// A normal emailed contact, to confirm the view still returns those too.
	if err := local.AddOrUpdate("alice@example.com", "Alice"); err != nil {
		t.Fatalf("seed emailed contact: %v", err)
	}

	got, err := api.ListContacts(coreapi.ContactFilter{SourceID: ""})
	if err != nil {
		t.Fatalf("ListContacts(All): %v", err)
	}

	var foundPhoneOnly, foundAlice bool
	for _, c := range got {
		switch c.Name {
		case "Phone Only Pat":
			foundPhoneOnly = true
		case "Alice":
			foundAlice = true
		}
	}
	if !foundPhoneOnly {
		t.Fatalf("email-less record missing from 'All' view (got %d contacts)", len(got))
	}
	if !foundAlice {
		t.Fatalf("emailed record missing from 'All' view (got %d contacts)", len(got))
	}
}

// seedMergedFixture: five distinct people as local contacts plus CardDAV
// duplicates (same name + primary email) of two of them, so raw pages are
// longer than unique pages. Names sort A…E.
func seedMergedFixture(t *testing.T, api *API, local *contact.Store, carddavStore *carddav.Store) {
	t.Helper()
	for _, p := range [][2]string{{"a@x", "Ann"}, {"b@x", "Bob"}, {"c@x", "Cid"}, {"d@x", "Dee"}, {"e@x", "Eve"}} {
		if err := local.AddOrUpdate(p[0], p[1]); err != nil {
			t.Fatalf("add local %s: %v", p[1], err)
		}
	}
	src, err := carddavStore.CreateSource(&carddav.SourceConfig{
		Name: "S1", Type: carddav.SourceTypeCardDAV, URL: "https://x", Enabled: true, SyncInterval: 60,
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}
	ab, err := carddavStore.CreateAddressbook(src.ID, "/ab/", "ab", true)
	if err != nil {
		t.Fatalf("create addressbook: %v", err)
	}
	for _, p := range [][3]string{{"cdv-c", "c@x", "Cid"}, {"cdv-e", "e@x", "Eve"}} {
		if err := carddavStore.UpsertContact(&carddav.Contact{ID: p[0], AddressbookID: ab.ID, Email: p[1], DisplayName: p[2]}); err != nil {
			t.Fatalf("upsert carddav %s: %v", p[2], err)
		}
	}
}

// TestAPI_ListContactsPage_MergedPagesThroughDuplicates (#529): with 7 raw
// records holding 5 unique people, paging by 3 must visit every person once,
// never split a duplicate pair across pages, report the raw offset to resume
// from, and stop exactly when the records are exhausted.
func TestAPI_ListContactsPage_MergedPagesThroughDuplicates(t *testing.T) {
	api, local, carddavStore := setupAPI(t)
	seedMergedFixture(t, api, local, carddavStore)

	names := map[string]int{}
	offset, pages := 0, 0
	for {
		page, err := api.ListContactsPage(coreapi.ContactFilter{Limit: 3, Offset: offset})
		if err != nil {
			t.Fatalf("page at %d: %v", offset, err)
		}
		pages++
		for _, c := range page.Contacts {
			names[c.Name]++
		}
		if page.NextOffset <= offset && page.HasMore {
			t.Fatalf("offset did not advance: %d -> %d", offset, page.NextOffset)
		}
		offset = page.NextOffset
		if !page.HasMore {
			break
		}
		if pages > 10 {
			t.Fatal("paging never terminated")
		}
	}
	if len(names) != 5 {
		t.Fatalf("expected 5 unique people, got %d: %v", len(names), names)
	}
	for n, c := range names {
		if c != 1 {
			t.Fatalf("%s appeared %d times across pages (duplicate pair split across a boundary?)", n, c)
		}
	}
	if offset != 7 {
		t.Fatalf("final raw offset = %d, want 7 (all raw records consumed)", offset)
	}
	if pages != 2 {
		t.Fatalf("expected 2 pages (3 + 2 unique), got %d", pages)
	}
}

// TestAPI_ListContactsPage_SourceViewPaging: per-source views report the
// plain offset arithmetic and a short page ends paging.
func TestAPI_ListContactsPage_SourceViewPaging(t *testing.T) {
	api, local, carddavStore := setupAPI(t)
	seedMergedFixture(t, api, local, carddavStore)

	p1, err := api.ListContactsPage(coreapi.ContactFilter{SourceID: SourceIDLocal, Limit: 3, Offset: 0})
	if err != nil || len(p1.Contacts) != 3 || p1.NextOffset != 3 || !p1.HasMore {
		t.Fatalf("local page 1 = %+v, %v", p1, err)
	}
	p2, err := api.ListContactsPage(coreapi.ContactFilter{SourceID: SourceIDLocal, Limit: 3, Offset: p1.NextOffset})
	if err != nil || len(p2.Contacts) != 2 || p2.NextOffset != 5 || p2.HasMore {
		t.Fatalf("local page 2 = %+v, %v", p2, err)
	}
}
