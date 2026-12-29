package nextjsnews

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Antosik/rito-news/internal/testutil"
	"github.com/google/uuid"
)

func newsPage(items string) string {
	return `<script id="__NEXT_DATA__" type="application/json">
{"props":{"pageProps":{"page":{"blades":[{"fragmentId":"news","items":` + items + `}]}}}}</script>`
}

func newsParser(page string) Parser {
	return Parser{
		BaseURL: "https://example.test", Locale: "en-us",
		HTTPClient: testutil.Client(func(*http.Request) string { return page }),
	}
}

func TestNewsArticleLinks(t *testing.T) {
	parser := newsParser(newsPage(`[
		{"title":"A card without a link","action":{"payload":{"url":"  "}}},
		{"title":"A internal","action":{"type":"weblink","payload":{"url":"/en-us/news/dev/rush"}}},
		{"title":"B absolute","action":{"type":"weblink","payload":{"url":"https://example.com/news"}}},
		{"title":"C external","action":{"type":"weblink","payload":{"url":"https://yearin.lol/","isExternal":true}}},
		{"title":"D video","action":{"type":"youtube_video","payload":{"url":"https://www.youtube.com/watch?v=abc"}}},
		{"title":"E new type","action":{"type":"new_type","payload":{"url":"https://example.com/news/new"}}},
		{"title":"F query","action":{"type":"weblink","payload":{"url":"en-us/news/my%2Farticle?ref=home#section"}}},
		{"title":"G network path","action":{"type":"weblink","payload":{"url":"//example.com/news/network","isExternal":true}}}
	]`))
	want := []string{
		parser.BaseURL + "/en-us/news/dev/rush/",
		"https://example.com/news",
		"https://yearin.lol/",
		"https://www.youtube.com/watch?v=abc",
		"https://example.com/news/new",
		parser.BaseURL + "/en-us/news/my%2Farticle/?ref=home#section",
		"https://example.com/news/network",
	}
	items, err := parser.GetItems(len(want))
	if err != nil || len(items) != len(want) {
		t.Fatalf("GetItems: got %d items, %v; want %d items", len(items), err, len(want))
	}
	for i, item := range items {
		uid := uuid.NewMD5(uuid.NameSpaceURL, []byte(want[i])).String()
		if item.URL != want[i] || item.UID != uid {
			t.Errorf("%s: URL, UID = %q, %q; want %q, %q", item.Title, item.URL, item.UID, want[i], uid)
		}
	}
}

func TestInvalidNewsData(t *testing.T) {
	for _, page := range []string{
		`<html>unavailable</html>`, newsPage(`[`), `<script id="__NEXT_DATA__">{}</script>`,
		newsPage(`null`), newsPage(`[{"action":{"payload":[]}}]`), newsPage(`[{"title":"Broken card"}]`),
		newsPage(`[{"action":{"payload":{"url":"/news/test","isExternal":true}}}]`),
	} {
		if items, err := newsParser(page).GetItems(5); items != nil || err == nil {
			t.Errorf("accepted %s", page)
		}
	}
}

func TestInvalidArticleLinks(t *testing.T) {
	for _, link := range []string{
		"/en-us/news/", "https://example.test/en-us/news/?page=1", "/news/", "/news/%2e%2e/story",
		"#section", "javascript:alert(1)", "https:///news/test", "/bad%escape", "/news/a b", "/news/a?ref=%ZZ",
	} {
		page := newsPage(`[{"title":"Broken card","action":{"payload":{"url":"` + link + `"}}}]`)
		if _, err := newsParser(page).GetItems(1); err == nil || !strings.Contains(err.Error(), "Broken card") {
			t.Errorf("expected article error for %q, got %v", link, err)
		}
	}
}

func TestEmptyNewsBlade(t *testing.T) {
	items, err := newsParser(newsPage(`[]`)).GetItems(5)
	if items == nil || len(items) != 0 || err != nil {
		t.Fatalf("GetItems = %#v, %v; want non-nil empty slice", items, err)
	}
}

func TestNewsTagTitles(t *testing.T) {
	parser := newsParser(newsPage(`[
		{"title":"A tagged","action":{"payload":{"url":"/en-us/news/tagged"}},"tags":[
			{"machineName":"patch_notes","title":"  Notas de la versión "},
			{"title":"  "},{"title":"Esports"},{"title":"Notas de la versión"},{"title":"Équilibrage"}
		]},
		{"title":"B untagged","action":{"payload":{"url":"/en-us/news/untagged"}}}
	]`))
	items, err := parser.GetItems(2)
	if err != nil || len(items) != 2 {
		t.Fatalf("GetItems: %v, %v", items, err)
	}
	if !slices.Equal(items[0].Tags, []string{"Notas de la versión", "Esports", "Équilibrage"}) {
		t.Errorf("unexpected tags: %v", items[0].Tags)
	}
	if tags := items[1].Tags; tags == nil || len(tags) != 0 {
		t.Errorf("untagged article: %#v", tags)
	}
}
