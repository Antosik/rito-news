//go:build integration

package integration

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Antosik/rito-news/lol"
	"github.com/Antosik/rito-news/lor"
	"github.com/Antosik/rito-news/riotgames"
	"github.com/Antosik/rito-news/tft"
	"github.com/Antosik/rito-news/val"
	"github.com/Antosik/rito-news/wr"
)

func articles[T any](t *testing.T, get func(int) ([]T, error)) []T {
	t.Helper()
	const count = 100
	items, err := get(count)
	if err != nil || len(items) == 0 || len(items) > count {
		t.Fatalf("GetItems(%d): %d articles, %v", count, len(items), err)
	}
	return items
}

func checkArticle(t *testing.T, title, uid, link string, date time.Time) {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" || strings.TrimSpace(title) == "" || uid == "" || date.IsZero() {
		t.Errorf("incomplete article: %q, %q, %q, %v", title, uid, link, date)
	}
}

func TestNews(t *testing.T) {
	for name, get := range map[string]func(int) ([]lol.NewsEntry, error){
		"LoL/ar-ae": lol.NewsClient{Locale: "ar-ae"}.GetItems,
		"TFT/id-id": tft.NewsClient{Locale: "id-id"}.GetItems,
		"VAL/en-au": val.NewsClient{Locale: "en-au"}.GetItems,
		"WR/en-us":  wr.NewsClient{Locale: "en-us"}.GetItems,
	} {
		t.Run(name, func(t *testing.T) {
			for _, item := range articles(t, get) {
				checkArticle(t, item.Title, item.UID, item.URL, item.Date)
			}
		})
	}
	t.Run("LoR/pt-br", func(t *testing.T) {
		for _, item := range articles(t, lor.NewsClient{Locale: "pt-br"}.GetItems) {
			checkArticle(t, item.Title, item.UID, item.URL, item.Date)
		}
	})
	t.Run("Riot/es", func(t *testing.T) {
		for _, item := range articles(t, riotgames.NewsClient{Locale: "es"}.GetItems) {
			checkArticle(t, item.Title, item.UID, item.URL, item.Date)
			if !strings.HasPrefix(item.URL, "https://www.riotgames.com/es/") {
				t.Errorf("unexpected locale: %s", item.URL)
			}
		}
	})
}

func TestEsports(t *testing.T) {
	t.Run("LoL/vi-vn", func(t *testing.T) {
		for _, item := range articles(t, lol.EsportsClient{Locale: "vi-vn"}.GetItems) {
			checkArticle(t, item.Title, item.UID, item.URL, item.Date)
		}
	})
	t.Run("VAL/ar-ae", func(t *testing.T) {
		for _, item := range articles(t, val.EsportsClient{Locale: "ar-ae"}.GetItems) {
			checkArticle(t, item.Title, item.UID, item.URL, item.Date)
		}
	})
}

func TestJobs(t *testing.T) {
	if _, err := (riotgames.JobsClient{Locale: "en"}).GetItems(); err != nil {
		t.Fatal(err)
	}
}

func TestStatus(t *testing.T) {
	for region, locales := range map[string][]string{"sg2": {"en_US", "th_TH"}, "me1": {"en_US", "ar_AE"}} {
		items, err := (lol.StatusClient{Region: region}).GetItemsForLocales(locales)
		if err != nil {
			t.Errorf("%s: %v", region, err)
			continue
		}
		for _, locale := range locales {
			if items[locale] == nil {
				t.Errorf("missing status slice for %s/%s", region, locale)
			}
		}
	}
}
