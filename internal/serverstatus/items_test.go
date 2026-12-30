package serverstatus

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Antosik/rito-news/internal/testutil"
)

func TestGetItemsRequiresStatusArrays(t *testing.T) {
	for _, payload := range []string{`{"maintenances":[]}`, `{"incidents":[],"maintenances":null}`, `null`} {
		client := testutil.Client(func(*http.Request) string { return payload })
		if _, err := (Feed[Entry]{Game: "lol", Region: "na1", HTTPClient: client}).GetItems("en-US"); err == nil {
			t.Errorf("accepted %s", payload)
		}
	}
	client := testutil.Client(func(*http.Request) string { return `{"incidents":[],"maintenances":[]}` })
	feed := Feed[Entry]{Game: "lol", Region: "na1", HTTPClient: client}
	if items, err := feed.GetItems("en-US"); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty status: %v, %v", items, err)
	}
}

func TestGetItemsSortsAndLocalizesPublishedUpdates(t *testing.T) {
	const payload = `{
	  "incidents": [{
	    "titles": [{"locale":"fr-FR","content":""},{"locale":"en-US","content":"Incident"}],
	    "updates": [
	      {"id":31,"publish":true,"created_at":"2025-01-03T00:00:00Z","translations":[
	        {"locale":"fr_FR","content":" "},{"locale":"FR-fr","content":"Corps"}]},
	      {"id":11,"publish":true,"created_at":"2025-01-01T00:00:00Z"},
	      {"id":10,"publish":false,"created_at":"2025-01-01T00:00:00Z"}
	    ]
	  }],
	  "maintenances": [{
	    "titles": [{"locale":"fr-fr","content":"Entretien"},{"locale":"en_US","content":"Maintenance"}],
	    "updates": [
	      {"id":32,"publish":true,"created_at":"2025-01-03T00:00:00Z"},
	      {"id":21,"publish":true,"created_at":"2025-01-02T00:00:00Z","translations":[
	        {"locale":"fr_FR","content":""},{"locale":"en_US","content":"Maintenance body"}]}
	    ]
	  }]
	}`
	client := testutil.Client(func(*http.Request) string { return payload })
	feed := Feed[Entry]{Game: "lol", Region: "euw1", HTTPClient: client}

	for _, locale := range []string{"fr-FR", "fr_FR"} {
		items, err := feed.GetItems(locale)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, item := range items {
			ids = append(ids, item.UID)
		}
		if want := []string{"11", "21", "31", "32"}; !slices.Equal(ids, want) {
			t.Fatalf("locale %q: IDs = %v; want %v", locale, ids, want)
		}
		if item := items[1]; item.Title != "Entretien" || item.Description != "Maintenance body" {
			t.Errorf("locale %q: expected localized title and English body, got %+v", locale, item)
		}
		if item := items[2]; item.Title != "Incident" || item.Description != "Corps" {
			t.Errorf("locale %q: expected English title and localized body, got %+v", locale, item)
		}
		if items[0].Description != "" {
			t.Errorf("locale %q: expected empty body without a translation", locale)
		}
	}
}
