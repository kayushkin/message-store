// Package peoplelookup asks people-store whose a handle is: a phone number, a
// Discord account, a Matrix user.
package peoplelookup

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Person is the person people-store resolves a handle to.
type Person struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// noPersonPrefix starts the error people-store's GET /identities/resolve
// answers, with a 404, when no person has the handle. Any other 404 is not
// people-store saying "nobody": it is a wrong URL or a route people-store does
// not have, and reading it as "nobody" would name no handle on the whole run
// without a word.
const noPersonPrefix = "not found: no person has "

// IsNoPersonBody reports whether a 404's body is people-store's own answer
// that no person has the handle.
func IsNoPersonBody(body []byte) bool {
	var answer struct {
		Error string `json:"error"`
	}
	return json.Unmarshal(body, &answer) == nil && strings.HasPrefix(answer.Error, noPersonPrefix)
}

// Lookup asks people-store at one URL.
type Lookup struct {
	storeURL string
	http     *http.Client
}

// New makes a lookup against people-store at storeURL.
func New(storeURL string) *Lookup {
	return &Lookup{storeURL: strings.TrimRight(storeURL, "/"), http: &http.Client{Timeout: time.Minute}}
}

// Resolve is the person who has the handle of this kind; found is false only
// when people-store answers that nobody has it.
func (l *Lookup) Resolve(kind, value string) (person Person, found bool, err error) {
	address := l.storeURL + "/identities/resolve?" + url.Values{"kind": {kind}, "value": {value}}.Encode()
	response, err := l.http.Get(address)
	if err != nil {
		return Person{}, false, fmt.Errorf("GET people-store /identities/resolve: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return Person{}, false, fmt.Errorf("GET people-store /identities/resolve: %w", err)
	}
	if response.StatusCode == http.StatusNotFound && IsNoPersonBody(body) {
		return Person{}, false, nil
	}
	if response.StatusCode != http.StatusOK {
		return Person{}, false, fmt.Errorf("GET %s/identities/resolve answered %d: %s", l.storeURL, response.StatusCode, strings.TrimSpace(string(body)))
	}
	var resolution struct {
		Person Person `json:"person"`
	}
	if err := json.Unmarshal(body, &resolution); err != nil {
		return Person{}, false, fmt.Errorf("people-store /identities/resolve: %w", err)
	}
	if resolution.Person.ID == "" {
		return Person{}, false, fmt.Errorf("people-store resolved %s %s to a person with no id", kind, value)
	}
	return resolution.Person, true, nil
}
