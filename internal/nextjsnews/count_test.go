package nextjsnews

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestNewsCountValidation(t *testing.T) {
	parser := Parser{}
	if items, err := parser.GetItems(0); err != nil || items == nil || len(items) != 0 {
		t.Fatalf("GetItems(0) = %#v, %v", items, err)
	}
	if items, err := parser.GetItems(-1); items != nil || err == nil {
		t.Fatalf("GetItems(-1) = %#v, %v", items, err)
	}
}

func TestNewsCountLimitsSortedItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<script id="__NEXT_DATA__" type="application/json">
{"props":{"pageProps":{"page":{"blades":[{"fragmentId":"news","items":[
  {"title":"Oldest","publishedAt":"2025-01-01T00:00:00Z","action":{"type":"weblink","payload":{"url":"/en-us/news/oldest/"}}},
  {"title":"Beta","publishedAt":"2025-01-02T00:00:00Z","action":{"type":"weblink","payload":{"url":"/en-us/news/beta/"}}},
  {"title":"Alpha","publishedAt":"2025-01-02T00:00:00Z","action":{"type":"weblink","payload":{"url":"/en-us/news/alpha/"}}}
]}]}}}}</script>`)
	}))
	defer server.Close()

	parser := Parser{BaseURL: server.URL, Locale: "en-us"}
	for _, tt := range []struct {
		count int
		want  []string
	}{
		{2, []string{"Alpha", "Beta"}},
		{math.MaxInt, []string{"Alpha", "Beta", "Oldest"}},
	} {
		items, err := parser.GetItems(tt.count)
		if err != nil {
			t.Fatalf("GetItems(%d): %v", tt.count, err)
		}
		titles := make([]string, len(items))
		for i, item := range items {
			titles[i] = item.Title
		}
		if !slices.Equal(titles, tt.want) {
			t.Errorf("GetItems(%d) = %v; want %v", tt.count, titles, tt.want)
		}
	}
}
