package lor

import (
	"net/http"
	"testing"

	"github.com/Antosik/rito-news/internal/testutil"
	"github.com/google/uuid"
)

func TestNewsResponse(t *testing.T) {
	var body string
	client := NewsClient{Locale: "en-us", HTTPClient: testutil.Client(func(*http.Request) string {
		if body == "" {
			t.Fatal("unexpected request")
		}
		return body
	})}
	if _, err := client.GetItems(-1); err == nil {
		t.Fatal("negative count accepted")
	}
	if items, err := client.GetItems(0); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("zero count: %v, %v", items, err)
	}
	for _, body = range []string{`{}`, `{"list":null}`, `{"list":[{"url":{"url":null}}]}`, `{"list":[{"url":{"url":"/news/"}}]}`} {
		if _, err := client.GetItems(1); err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	body = `{"list":[]}`
	if items, err := client.GetItems(1); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty list: %v, %v", items, err)
	}
	body = `{"list":[
		{"url":{"url":"/en-us/news/test/"}},
		{"external_link":"https://example.com/a/"},
		{"url":{"url":"/news/other?ref=x#section"}}
	]}`
	want := []string{
		"https://playruneterra.com/en-us/news/test/",
		"https://example.com/a/",
		"https://playruneterra.com/en-us/news/other/?ref=x#section",
	}
	items, err := client.GetItems(3)
	if err != nil || len(items) != len(want) {
		t.Fatalf("unexpected result: %v, %v", items, err)
	}
	for i, link := range want {
		if items[i].URL != link || items[i].UID != uuid.NewMD5(uuid.NameSpaceURL, []byte(link)).String() {
			t.Errorf("item: %+v", items[i])
		}
	}
}

func TestNewsCountSkipsLinklessCards(t *testing.T) {
	const patch = `{"title":"Notas da Atualização 5.6","date":"2024-06-18T16:45:00Z","url":{"url":"/news/game-updates/patch-5-6-notes"}}`
	calls := 0
	client := NewsClient{Locale: "pt-br", HTTPClient: testutil.Client(func(r *http.Request) string {
		calls++
		query := r.URL.Query()
		if query.Get("locale") != "pt-br" {
			t.Errorf("unexpected locale: %s", r.URL)
		}
		switch {
		case query.Get("offset") == "0" && query.Get("limit") == "2":
			return `{"totalCount":3,"list":[{"url":{"url":"/news/next"},"date":"2024-07-01T00:00:00Z"},
				{"title":"Notas da Atualização 5.6","date":"2024-06-18T16:45:00Z","url":{"url":null}}]}`
		case query.Get("offset") == "2" && query.Get("limit") == "1":
			return `{"totalCount":3,"list":[` + patch + `]}`
		default:
			t.Fatalf("unexpected page: %s", r.URL)
			return ""
		}
	})}
	items, err := client.GetItems(2)
	if err != nil || len(items) != 2 || calls != 2 || items[0].URL != "https://playruneterra.com/pt-br/news/game-updates/patch-5-6-notes/" {
		t.Fatalf("got %v, %v in %d calls", items, err, calls)
	}
}

func TestNewsPageWithoutTotal(t *testing.T) {
	client := NewsClient{Locale: "en-us", HTTPClient: testutil.Client(func(r *http.Request) string {
		if r.URL.Query().Get("offset") == "0" {
			return `{"list":[{"url":{"url":"  "}},{"url":{"url":"/news/new"}}]}`
		}
		return `{"list":[{"url":{"url":"/news/old"}}]}`
	})}
	if items, err := client.GetItems(2); err != nil || len(items) != 2 || items[1].URL != "https://playruneterra.com/en-us/news/old/" {
		t.Fatalf("unexpected page: %v, %v", items, err)
	}
}
