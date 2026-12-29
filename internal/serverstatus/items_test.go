package serverstatus

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestGetItemsRequiresStatusArrays(t *testing.T) {
	tests := map[string]string{
		"missing incidents":     `{"maintenances":[]}`,
		"missing maintenances":  `{"incidents":[]}`,
		"null incidents":        `{"incidents":null,"maintenances":[]}`,
		"null maintenances":     `{"incidents":[],"maintenances":null}`,
		"null response":         `null`,
		"empty arrays accepted": `{"incidents":[],"maintenances":[]}`,
	}
	for name, payload := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, payload)
			}))
			defer server.Close()

			items, err := GetItems(server.URL, "en-US")
			if name == "empty arrays accepted" {
				if err != nil || len(items) != 0 {
					t.Fatalf("GetItems = %v, %v; want no entries and no error", items, err)
				}
			} else if err == nil {
				t.Fatal("GetItems accepted missing or null status arrays")
			}
		})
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, payload)
	}))
	defer server.Close()

	for _, locale := range []string{"fr-FR", "fr_FR"} {
		items, err := GetItems(server.URL, locale)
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
