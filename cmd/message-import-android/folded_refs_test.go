package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// journal-store answers GET /entries with a list, empty when nothing matches,
// and never with a 404; a 404 is a URL that is not journal-store.
func TestFoldedRefsFailsWhenTheJournalURLIsNotJournalStore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/entries" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("source") != "flip3-sms" || r.URL.Query().Get("include_deleted") != "true" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`[{"id":"entry_000004","kind":"transcript","source":"flip3-sms","source_ref":"+15550100/2023-11-14"}]` + "\n"))
	}))
	defer server.Close()
	refs, err := runner{foldIntoSource: "flip3-sms", journalStoreURL: server.URL}.foldedRefs()
	if err != nil || len(refs) != 1 || !refs["+15550100/2023-11-14"] {
		t.Errorf("journal-store: refs = %v, err = %v", refs, err)
	}
	if refs, err := (runner{foldIntoSource: "flip3-sms", journalStoreURL: server.URL + "/not-journal-store"}).foldedRefs(); err == nil {
		t.Errorf("a 404 was read as no entries: refs = %v", refs)
	}
}
