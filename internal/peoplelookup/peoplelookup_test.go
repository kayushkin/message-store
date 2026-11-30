package peoplelookup

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The bodies below are what people-store answers, read from a live
// GET /identities/resolve and from its server.go: a person found is 200
// {"identity":…,"person":…}; nobody is a 404 whose error starts "not found:
// no person has".
func TestResolveTellsPeopleStoresNobodyFromAnyOther404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/identities/resolve" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("value") {
		case "+15550100":
			w.Write([]byte(`{"identity":{"id":"identity_000003","person_id":"person_000007","kind":"phone","value":"+15550100"},` +
				`"person":{"id":"person_000007","display_name":"Carol"}}`))
		case "+15550199":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found: no person has phone +15550199"}` + "\n"))
		case "+15550142":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found: person person_000042"}` + "\n"))
		default:
			t.Errorf("value = %q", r.URL.Query().Get("value"))
		}
	}))
	defer server.Close()
	lookup := New(server.URL + "/")

	person, found, err := lookup.Resolve("phone", "+15550100")
	if err != nil || !found || person.ID != "person_000007" || person.DisplayName != "Carol" {
		t.Errorf("a linked number = %+v, %v, %v", person, found, err)
	}
	if person, found, err := lookup.Resolve("phone", "+15550199"); err != nil || found || person.ID != "" {
		t.Errorf("a number nobody has = %+v, %v, %v", person, found, err)
	}
	if _, _, err := lookup.Resolve("phone", "+15550142"); err == nil {
		t.Error("a 404 that is not people-store's nobody was read as nobody")
	}
	if _, _, err := New(server.URL+"/wrong-service").Resolve("phone", "+15550100"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a URL that is not people-store: %v", err)
	}
}

func TestResolveRefusesAPersonWithNoID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"person":{}}`))
	}))
	defer server.Close()
	if _, _, err := New(server.URL).Resolve("discord", "42"); err == nil {
		t.Error("a person with no id was accepted")
	}
}
