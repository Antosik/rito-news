package serverstatus_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/Antosik/rito-news/internal/testutil"
	"github.com/Antosik/rito-news/lol"
	"github.com/Antosik/rito-news/lor"
	"github.com/Antosik/rito-news/val"
	"github.com/Antosik/rito-news/wr"
)

const statusPayload = `{
  "incidents": [{
    "titles":[{"locale":"en_US","content":"Incident"},{"locale":"fr_FR","content":"Incident FR"}],
    "updates":[
      {"id":42,"author":"Riot","publish":true,"created_at":"2025-01-02T00:00:00Z",
       "translations":[{"locale":"en_US","content":"Service interruption"}]}
    ]
  }],
  "maintenances": [{
    "titles":[{"locale":"en_US","content":"Maintenance"}],
    "updates":[{"id":41,"publish":true,"created_at":"2025-01-01T00:00:00Z"}]
  }]
}`

func TestStatusLocales(t *testing.T) {
	calls := 0
	client := lol.StatusClient{Region: "euw1", HTTPClient: testutil.Client(func(*http.Request) string {
		calls++
		return statusPayload
	})}
	if items, err := client.GetItemsForLocales([]string{""}); err != nil || len(items) != 0 || calls != 0 {
		t.Fatalf("empty locales: %v, %v, %d calls", items, err, calls)
	}
	items, err := client.GetItemsForLocales([]string{"fr-FR", "", "en-US", "fr_FR", "fr-FR"})
	if err != nil || calls != 1 || len(items) != 3 || len(items["fr-FR"]) != 2 || len(items["en-US"]) != 2 {
		t.Fatalf("batch: %v, %v, %d calls", items, err, calls)
	}
	single, err := client.GetItems("fr-FR")
	if err != nil || !slices.Equal(single, items["fr-FR"]) || !slices.Equal(single, items["fr_FR"]) {
		t.Fatalf("single: %v, %v; batch: %v", single, err, items)
	}
	items["fr_FR"][1] = lol.StatusEntry{}
	if items["fr-FR"][1].Title != "Incident FR" || items["en-US"][1].Title != "Incident" {
		t.Fatalf("expected independent translations: %v", items)
	}
}

func TestStatusRouting(t *testing.T) {
	cdn := func(game, region string) *http.Client {
		return testutil.Client(func(req *http.Request) string {
			want := "https://" + game + ".secure.dyn.riotcdn.net/channels/public/x/status/" + region + ".json"
			if req.URL.String() != want {
				t.Errorf("got %s, want %s", req.URL, want)
			}
			return statusPayload
		})
	}
	const base = "https://status.riotgames.com/"
	const suffix = "&locale=en_US&id=42"
	for region, source := range map[string]string{"ph2": "sg2", "th2": "sg2", "me1": "me1"} {
		items, err := (lol.StatusClient{Region: region, HTTPClient: cdn("lol", source)}).GetItems("en-US")
		if err != nil || len(items) != 2 || items[1].URL != base+"lol?region="+region+suffix {
			t.Errorf("LoL %s: %v, %v", region, items, err)
		}
	}
	lorItems, err := (lor.StatusClient{Region: "europe", HTTPClient: cdn("bacon", "europe")}).GetItems("en-US")
	if err != nil || len(lorItems) != 2 || lorItems[1].URL != base+"lor?region=europe"+suffix {
		t.Errorf("LoR: %v, %v", lorItems, err)
	}
	valItems, err := (val.StatusClient{Region: "eu", HTTPClient: cdn("valorant", "eu")}).GetItems("en-US")
	if err != nil || len(valItems) != 2 || valItems[1].URL != base+"valorant?region=eu"+suffix {
		t.Errorf("VAL: %v, %v", valItems, err)
	}
	wrItems, err := (wr.StatusClient{Region: "sea", HTTPClient: cdn("wildrift", "sea")}).GetItems("en-US")
	if err != nil || len(wrItems) != 2 || wrItems[1].URL != base+"wildrift?region=sea"+suffix {
		t.Errorf("WR: %v, %v", wrItems, err)
	}
}

func BenchmarkStatusClientsLocales(b *testing.B) {
	client := lol.StatusClient{Region: "euw1", HTTPClient: testutil.Client(func(*http.Request) string { return statusPayload })}
	locales := []string{"en-US", "fr-FR", "de-DE", "es-ES", "it-IT"}
	b.Run("Single", func(b *testing.B) {
		for b.Loop() {
			for _, locale := range locales {
				if _, err := client.GetItems(locale); err != nil {
					b.Fatal(err)
				}
			}
		}
	})
	b.Run("Batch", func(b *testing.B) {
		for b.Loop() {
			if _, err := client.GetItemsForLocales(locales); err != nil {
				b.Fatal(err)
			}
		}
	})
}
