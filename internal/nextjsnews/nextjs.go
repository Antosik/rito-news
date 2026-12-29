// Package nextjsnews parses Riot's Next.js news pages.
package nextjsnews

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Antosik/rito-news/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/net/html"
)

type Item struct {
	UID         string    `json:"uid"` // Derived from the article URL.
	Authors     []string  `json:"authors"`
	Categories  []string  `json:"categories"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Tags        []string  `json:"tags"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
}

type rawTag struct {
	Title       string `json:"title"`
	MachineName string `json:"machineName"`
}

type rawItem struct {
	Title  string    `json:"title"`
	Date   time.Time `json:"publishedAt"`
	Action struct {
		Type    string `json:"type"` // 'weblink', 'youtube_video'
		Payload struct {
			URL        string `json:"url"`
			IsExternal bool   `json:"isExternal"`
		} `json:"payload"`
	} `json:"action"`
	Media struct {
		Type string `json:"type"` // 'image'
		URL  string `json:"url"`
	} `json:"media"`
	Description struct {
		Type string `json:"type"` // 'html'
		Body string `json:"body"`
	} `json:"description"`
	Category struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		MachineName string `json:"machineName"`
	} `json:"category"`
	Tags []rawTag `json:"tags"`
}

type rawDataBladeResponse struct {
	Type       string    `json:"type"`
	FragmentID string    `json:"fragmentId"` // should be 'news'
	Items      []rawItem `json:"items"`
}

type rawDataResponse struct {
	Props struct {
		PageProps struct {
			Page struct {
				Blades []rawDataBladeResponse `json:"blades"`
			} `json:"page"`
		} `json:"pageProps"`
	} `json:"props"`
}

type Parser struct {
	BaseURL    string
	Locale     string
	HTTPClient *http.Client
}

func (parser Parser) loadData() ([]rawItem, error) {
	url := fmt.Sprintf(
		"%s/%s/news/",
		parser.BaseURL,
		parser.Locale,
	)

	body, err := utils.OpenHTML(parser.HTTPClient, url)
	if err != nil {
		return nil, fmt.Errorf("can't get html content: %w", err)
	}

	defer body.Close()

	content, err := extractNextData(body)
	if err != nil {
		return nil, fmt.Errorf("can't read news page content: %w", err)
	}

	var response rawDataResponse
	if err := json.Unmarshal(content, &response); err != nil {
		return nil, fmt.Errorf("can't decode __NEXT_DATA__: %w", err)
	}

	var emptyItems []rawItem
	for _, item := range response.Props.PageProps.Page.Blades {
		if item.FragmentID != "news" || item.Items == nil {
			continue
		}
		if len(item.Items) != 0 {
			return item.Items, nil
		}
		emptyItems = item.Items
	}
	if emptyItems != nil {
		return emptyItems, nil
	}
	return nil, fmt.Errorf("can't find news items at props.pageProps.page.blades")
}

func extractNextData(body io.Reader) ([]byte, error) {
	tokenizer := html.NewTokenizer(body)
	for {
		token := tokenizer.Next()
		if token == html.ErrorToken {
			if err := tokenizer.Err(); !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("can't read news page: %w", err)
			}
			return nil, fmt.Errorf("can't find __NEXT_DATA__ in news page")
		}
		if token != html.StartTagToken || !isNextScript(tokenizer) {
			continue
		}

		if tokenizer.Next() != html.TextToken || len(bytes.TrimSpace(tokenizer.Raw())) == 0 {
			return nil, fmt.Errorf("can't find __NEXT_DATA__ content in news page")
		}
		// Raw preserves JSON escapes and is only valid until the next token.
		content := bytes.Clone(tokenizer.Raw())
		if tokenizer.Next() != html.EndTagToken {
			if err := tokenizer.Err(); err != nil {
				return nil, fmt.Errorf("unterminated __NEXT_DATA__ script: %w", err)
			}
			return nil, fmt.Errorf("unterminated __NEXT_DATA__ script")
		}
		return content, nil
	}
}

func isNextScript(tokenizer *html.Tokenizer) bool {
	tag, hasAttr := tokenizer.TagName()
	if string(tag) != "script" {
		return false
	}
	for hasAttr {
		key, value, more := tokenizer.TagAttr()
		if string(key) == "id" && string(value) == "__NEXT_DATA__" {
			return true
		}
		hasAttr = more
	}
	return false
}

func (parser Parser) getLinkForItem(item rawItem) (string, error) {
	link := strings.TrimSpace(item.Action.Payload.URL)
	scheme, host, _ := strings.Cut(parser.BaseURL, "://")
	if strings.HasPrefix(link, "//") {
		link = scheme + ":" + link
	}
	parsed, err := utils.ParseArticleLink(link, host, parser.Locale)
	if err != nil {
		return "", fmt.Errorf("news article %q: %w", item.Title, err)
	}
	if parsed.IsAbs() {
		return link, nil
	}
	if item.Action.Payload.IsExternal || item.Action.Type == "youtube_video" {
		return "", fmt.Errorf("news article %q: expected external URL, got %q", item.Title, link)
	}

	return parser.BaseURL + "/" + utils.ArticlePath(link), nil
}

func (parser Parser) transformRawItems(rawItems []rawItem, count int) ([]Item, error) {
	items := make([]Item, 0, min(count, len(rawItems)))

	for _, rawItem := range rawItems {
		if strings.TrimSpace(rawItem.Action.Payload.URL) == "" {
			continue
		}
		url, err := parser.getLinkForItem(rawItem)
		if err != nil {
			return nil, err
		}
		uid := uuid.NewMD5(uuid.NameSpaceURL, []byte(url)).String()

		authors := make([]string, 0)
		categories := []string{rawItem.Category.Title}
		tags := make([]string, 0, len(rawItem.Tags))
		for _, tag := range rawItem.Tags {
			if title := strings.TrimSpace(tag.Title); title != "" {
				tags = append(tags, title)
			}
		}

		items = append(items, Item{
			UID:         uid,
			Authors:     authors,
			Categories:  categories,
			Date:        rawItem.Date,
			Description: rawItem.Description.Body,
			Image:       rawItem.Media.URL,
			Tags:        utils.Unique(tags),
			Title:       rawItem.Title,
			URL:         url,
		})
		if len(items) == count {
			break
		}
	}

	if len(rawItems) > 0 && len(items) == 0 {
		return nil, fmt.Errorf("news articles have no links")
	}
	return items, nil
}

func (parser Parser) GetItems(count int) ([]Item, error) {
	if count < 0 {
		return nil, fmt.Errorf("news items count must be non-negative: %d", count)
	}
	if count == 0 {
		return []Item{}, nil
	}

	rawItems, err := parser.loadData()
	if err != nil {
		return nil, fmt.Errorf("can't load news page data: %w", err)
	}

	sort.Slice(rawItems, func(i, j int) bool {
		datecomp := rawItems[i].Date.Compare(rawItems[j].Date)

		if datecomp == 0 {
			return rawItems[i].Title < rawItems[j].Title
		}

		return datecomp > 0
	})

	return parser.transformRawItems(rawItems, count)
}
