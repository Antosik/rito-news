package riotgames

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Antosik/rito-news/internal/testutil"
)

func TestHTTPClient(t *testing.T) {
	var paths []string
	client := testutil.Client(func(req *http.Request) string {
		paths = append(paths, req.URL.Path)
		switch req.URL.Path {
		case "/en":
			return `<a class="whats-happening__cta" href="/en/news"></a><a class="careers__cta" href="/en/jobs"></a>`
		case "/en/news":
			return `<div class="js-newsfeed-wrapper" data-props='{"articles":[]}'></div>`
		case "/en/jobs":
			return `<div class="js-job-list-wrapper" data-props='{"jobs":[]}'></div>`
		}
		t.Fatalf("unexpected request %s", req.URL)
		return ""
	})
	if _, err := (NewsClient{Locale: "en", HTTPClient: client}).GetItems(1); err != nil {
		t.Fatal(err)
	}
	if _, err := (JobsClient{Locale: "en", HTTPClient: client}).GetItems(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(paths, []string{"/en", "/en/news", "/en", "/en/jobs"}) || client.Timeout != 0 {
		t.Fatalf("requests %v, timeout %v", paths, client.Timeout)
	}
}

func TestNewsArchive(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/news.html")
	if err != nil {
		t.Fatal(err)
	}

	client := NewsClient{Locale: "es"}

	items, err := client.parseNews(bytes.NewReader(data), 100)
	if err != nil || len(items) != 2 {
		t.Fatalf("archive: got %d entries, %v", len(items), err)
	}

	// Published feeds identify external stories by their local Riot Games URL.
	first, last := items[0], items[1]

	if first.UID != "8f767fbe-428d-397b-bba6-26e0eec32217" || first.Date.Format("2006-01-02") != "2026-11-16" ||
		first.Category != "" {
		t.Errorf("unexpected older article: %+v", first)
	}

	checkFeatured(t, last)

	one, err := client.parseNews(bytes.NewReader(data), 1)
	if err != nil || len(one) != 1 || one[0] != last {
		t.Fatalf("count=1: %v, %v", one, err)
	}
}

func checkFeatured(t *testing.T, item NewsEntry) {
	t.Helper()

	if item.URL != "https://www.riotgames.com/es/noticias/winter-break-2026-es" ||
		item.Description != "Riot & sus equipos" || item.Category != "Noticias" ||
		item.Title != "Vacaciones de invierno" || item.Image != "https://www.riotgames.com/darkroom/image.png" {
		t.Errorf("unexpected featured article: %+v", item)
	}
}

func TestNewsArchiveWithoutFeaturedArticle(t *testing.T) {
	t.Parallel()

	const page = `<div class="js-newsfeed-wrapper" data-props='{"articles":[{
		"shortHeadline":"Title","displayDate":"2026-12-18T23:00:00Z","__fullUrlPath":"/notícias/title"
	}]}'></div>`

	items, err := (NewsClient{Locale: "pt-br"}).parseNews(strings.NewReader(page), 1)
	if err != nil || len(items) != 1 || items[0].URL != "https://www.riotgames.com/pt-br/notícias/title" ||
		items[0].Date.Format("2006-01-02T15:04:05Z07:00") != "2026-12-18T00:00:00Z" {
		t.Fatalf("article: %v, %v", items, err)
	}
}

func TestNewsPreservesSpacesInPublishedURLs(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct{ locale, path, uid string }{
		{
			locale: "tr",
			path:   `/haberler/VALORANT'ın yeni yılı için sahne hazır.`,
			uid:    "10561d0a-88a6-32fa-95ae-3c75dd80a9f0",
		},
		{
			locale: "vi",
			path:   `/news/Hãy xem bài hát chủ đề và video âm nhạc Champions 2025: "Last Shot" do templuv và 347aidan thể hiện.`,
			uid:    "bc40aee9-44eb-3b1d-b4b0-51eff5dec1ff",
		},
	} {
		props := fmt.Sprintf(`{"articles":[{
			"shortHeadline":"Title","displayDate":"2026-01-06T14:15:00Z","__fullUrlPath":%q
		}]}`, tt.path)
		page := `<div class="js-newsfeed-wrapper" data-props="` + html.EscapeString(props) + `"></div>`
		items, err := (NewsClient{Locale: tt.locale}).parseNews(strings.NewReader(page), 1)
		if err != nil || len(items) != 1 || items[0].URL != "https://www.riotgames.com/"+tt.locale+tt.path ||
			items[0].UID != tt.uid {
			t.Errorf("%s: got %v, %v", tt.locale, items, err)
		}
	}
}

func TestInvalidNewsArchive(t *testing.T) {
	t.Parallel()

	for _, page := range []string{
		`<div class="js-load-more"></div>`,
		`<div class="js-newsfeed-wrapper" data-props="{"></div>`,
		`<div class="js-newsfeed-wrapper" data-props='{"articles":null}'></div>`,
		`<div class="js-newsfeed-wrapper" data-props='{"articles":[{}]}'></div>`,
		`<div class="js-newsfeed-wrapper" data-props='{"articles":[{"__fullUrlPath":"/news/story"}]}'></div>`,
		`<div class="js-newsfeed-wrapper" data-props='{"articles":[{
			"shortHeadline":"Title","displayDate":"2026-01-06T14:15:00Z","__fullUrlPath":"/news/story?q=bad query"
		}]}'></div>`,
	} {
		if _, err := (NewsClient{Locale: "en"}).parseNews(strings.NewReader(page), 10); err == nil {
			t.Errorf("accepted invalid page: %s", page)
		}
	}
	const badDate = `<div class="js-newsfeed-wrapper" data-props='{"articles":[{
		"shortHeadline":"Title","displayDate":"bad","__fullUrlPath":"/news/story"
	}]}'></div>`
	var parseErr *time.ParseError
	if _, err := (NewsClient{Locale: "en"}).parseNews(strings.NewReader(badDate), 1); !errors.As(err, &parseErr) {
		t.Fatalf("expected invalid display date, got %v", err)
	}
}

func TestNewsCount(t *testing.T) {
	t.Parallel()

	client := NewsClient{Locale: "en"}

	if _, err := client.GetItems(-1); err == nil {
		t.Error("negative count accepted")
	}

	if items, err := client.GetItems(0); err != nil || items == nil || len(items) != 0 {
		t.Errorf("count=0: %v, %v", items, err)
	}
}
