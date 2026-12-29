package riotgames

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/Antosik/rito-news/internal/utils"
	"golang.org/x/net/html"
)

const riotURL = "https://www.riotgames.com"

const maxWidgetSize = 32 << 20

var (
	errPageLink = errors.New("missing or invalid page link")
	errWidget   = errors.New("can't find widget")
)

func pageLink(locale, selector string) (string, error) {
	main, err := utils.RunGETHTMLRequest(riotURL + "/" + locale)
	if err != nil {
		return "", fmt.Errorf("can't get main page html content: %w", err)
	}

	doc, err := utils.ReadHTML(main)
	if err != nil {
		return "", fmt.Errorf("can't read main page content: %w", err)
	}

	link := doc.Find(selector).AttrOr("href", "")
	if strings.HasPrefix(link, riotURL+"/") {
		return link, nil
	}

	if !strings.HasPrefix(link, "/") || strings.HasPrefix(link, "//") {
		return "", fmt.Errorf("%w for %s", errPageLink, selector)
	}

	return riotURL + link, nil
}

// The news archive is a single multi-megabyte attribute. Decode directly from
// the tokenizer's buffer instead of retaining a DOM and copies of the page.
func readWidget(r io.Reader, class string, result any) error {
	tokenizer := html.NewTokenizer(r)
	tokenizer.SetMaxBuf(maxWidgetSize)

	for {
		switch tokenizer.Next() {
		case html.TextToken, html.EndTagToken, html.CommentToken, html.DoctypeToken:
			continue
		case html.ErrorToken:
			if errors.Is(tokenizer.Err(), io.EOF) {
				return fmt.Errorf("%w %s", errWidget, class)
			}

			return fmt.Errorf("can't read widget %s: %w", class, tokenizer.Err())
		case html.StartTagToken, html.SelfClosingTagToken:
			props, match := widgetProps(tokenizer, class)
			if !match {
				continue
			}

			if err := json.Unmarshal(props, result); err != nil {
				return fmt.Errorf("can't decode %s data-props: %w", class, err)
			}

			return nil
		}
	}
}

func widgetProps(tokenizer *html.Tokenizer, class string) ([]byte, bool) {
	var (
		props []byte
		match bool
	)

	for _, more := tokenizer.TagName(); more; {
		var key, value []byte

		key, value, more = tokenizer.TagAttr()

		switch string(key) {
		case "class":
			match = slices.Contains(strings.Fields(string(value)), class)
		case "data-props":
			props = value
		}
	}

	return props, match
}
