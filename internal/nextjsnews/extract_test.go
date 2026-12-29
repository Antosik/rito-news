package nextjsnews

import (
	"strings"
	"testing"
)

func TestExtractNextData(t *testing.T) {
	const payload = `{"description":"<p>A &amp; B \u003c C</p>"}`
	page := `<div id="__NEXT_DATA__">wrong element</div>
		<!-- <script id="__NEXT_DATA__">comment</script> -->
		<script type='application/json' data-other=">" id='__NEXT_DATA__'>` + payload + `</script>`
	got, err := extractNextData(strings.NewReader(page))
	if err != nil || string(got) != payload {
		t.Fatalf("extractNextData = %q, %v; want %q", got, err, payload)
	}

	if _, err := extractNextData(strings.NewReader(`<script id="__NEXT_DATA__">` + payload)); err == nil {
		t.Error("extractNextData accepted an unterminated script")
	}
}

func BenchmarkExtractNextData(b *testing.B) {
	card := `<article><a href="/news/article/">` + strings.Repeat("x", 450) + `</a></article>`
	item := `{"title":"News","description":{"body":"` + strings.Repeat("y", 1950) + `"}}`
	page := strings.Repeat(card, 200) + newsPage("["+strings.Repeat(item+",", 199)+item+"]")
	b.SetBytes(int64(len(page)))
	for b.Loop() {
		if _, err := extractNextData(strings.NewReader(page)); err != nil {
			b.Fatal(err)
		}
	}
}
