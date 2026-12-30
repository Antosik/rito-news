package utils_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"reflect"
	"testing"

	"github.com/Antosik/rito-news/internal/testutil"
	"github.com/Antosik/rito-news/lol"
	"github.com/Antosik/rito-news/val"
	"github.com/google/uuid"
)

func TestEsportsRequests(t *testing.T) {
	const locale = `en-"us`
	client := func(host, game string) *http.Client {
		return testutil.Client(func(r *http.Request) string {
			query := r.URL.Query()
			if r.URL.Host != host || r.URL.Path != "/api/gql" || query.Get("operationName") != "LoadMoreNewsList" ||
				r.Header.Get("Apollographql-Client-Name") != "Esports Web" {
				t.Errorf("unexpected GraphQL request: %s", r.URL)
			}
			checkJSON(t, query.Get("variables"), `{"limit":1,"offset":0,
				"sort":[{"publishingDates":{"displayedPublishDate":"DESC"}}],
				"where":{"channel":{"_ref":{"eq":"channel.`+game+`_esports_website.en-\"us"}}}}`)
			checkJSON(t, query.Get("extensions"), `{"persistedQuery":{"version":1,
				"sha256Hash":"790cc5ed50dd93011f92b3ed1bfcb98c70b5353f5fb718e90590e08a2e9124ff"}}`)
			return `{"data":{"allArticle":[{"path":{"current":"/news/test/"}},{"externalUrl":"https://example.com/"}]}}`
		})
	}
	league := lol.EsportsClient{Locale: locale, HTTPClient: client("lolesports.com", "league_of_legends")}
	want := "https://lolesports.com/news/test"
	if items, err := league.GetItems(1); err != nil || len(items) != 1 || items[0].URL != want ||
		items[0].UID != uuid.NewMD5(uuid.NameSpaceURL, []byte(want)).String() {
		t.Fatalf("LoL: %v, %v", items, err)
	}
	valorant := val.EsportsClient{Locale: locale, HTTPClient: client("valorantesports.com", "valorant")}
	if items, err := valorant.GetItems(1); err != nil || len(items) != 1 || items[0].URL != "https://valorantesports.com/news/test" {
		t.Fatalf("VAL: %v, %v", items, err)
	}
}

func checkJSON(t *testing.T, got, want string) {
	t.Helper()
	var a, b any
	if json.Unmarshal([]byte(got), &a) != nil || json.Unmarshal([]byte(want), &b) != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestEsportsPreservesTrailingSpacesInPublishedURLs(t *testing.T) {
	client := lol.EsportsClient{Locale: "ko-kr", HTTPClient: testutil.Client(func(*http.Request) string {
		return `{"data":{"allArticle":[
			{"path":{"current":"/news/lck-investigation-results "}},
			{"externalUrl":"https://www.youtube.com/watch?v=oCo4kE25LMg "}
		]}}`
	})}

	items, err := client.GetItems(2)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"https://lolesports.com/news/lck-investigation-results ": "a03e8d3f-046c-3b56-81e5-c94c6b9a1605",
		"https://www.youtube.com/watch?v=oCo4kE25LMg ":           "9552784a-4d1f-3744-ba7a-5f056102db4d",
	}
	got := make(map[string]string, len(items))
	for _, item := range items {
		got[item.URL] = item.UID
	}

	if !maps.Equal(got, want) {
		t.Fatalf("published URLs and IDs: got %q, want %q", got, want)
	}
}

func TestEsportsResponse(t *testing.T) {
	var body string
	client := lol.EsportsClient{Locale: "en-us", HTTPClient: testutil.Client(func(*http.Request) string {
		if body == "" {
			t.Fatal("unexpected request")
		}
		return body
	})}
	if _, err := client.GetItems(-1); err == nil {
		t.Error("negative count accepted")
	}
	if items, err := client.GetItems(0); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("zero count: %v, %v", items, err)
	}
	for _, body = range []string{
		`{}`, `{"data":{"allArticle":null}}`,
		`{"data":{"allArticle":[{"path":{"current":"a"}}]},"errors":[{"message":"partial"}]}`,
		`{"data":{"allArticle":[{}]}}`,
		`{"data":{"allArticle":[{"path":{"current":"//example.com"}}]}}`,
		`{"data":{"allArticle":[{"path":{"current":"/news/ "}}]}}`,
		`{"data":{"allArticle":[{"path":{"current":"/news/bad slug"}}]}}`,
		`{"data":{"allArticle":[{"path":{"current":"/news/story?q=value "}}]}}`,
		`{"data":{"allArticle":[{"path":{"current":"/news/story\t"}}]}}`,
		`{"data":{"allArticle":[{"externalUrl":"javascript:alert(1)"}]}}`,
	} {
		if items, err := client.GetItems(1); err == nil || items != nil {
			t.Errorf("accepted %s", body)
		}
	}
	body = `{"data":{"allArticle":[]}}`
	if items, err := client.GetItems(1); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty list: %v, %v", items, err)
	}
	body = `{"data":{"allArticle":[{},{"externalUrl":"https://example.com/a/"}]}}`
	if items, err := client.GetItems(1); err != nil || len(items) != 1 || items[0].URL != "https://example.com/a/" {
		t.Fatalf("external link: %v, %v", items, err)
	}
}
