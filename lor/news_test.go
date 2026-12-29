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
	for _, body = range []string{`{}`, `{"list":null}`} {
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
		{"url":{"url":"/news/other/"}}
	]}`
	want := []string{"https://playruneterra.com/en-us/news/test/", "https://example.com/a/", "https://playruneterra.com/en-us/news/other/"}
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
