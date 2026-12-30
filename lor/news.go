package lor

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Antosik/rito-news/internal/utils"
	"github.com/google/uuid"
)

// Legends of Runeterra news entry.
type NewsEntry struct {
	UID         string    `json:"uid"`
	Authors     []string  `json:"authors"`
	Categories  []string  `json:"categories"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Tags        []string  `json:"tags"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
}

type rawNewsEntry struct {
	UID         string `json:"uid"`
	ArticleTags []struct {
		Title string `json:"title"`
	} `json:"article_tags"`
	Author []struct {
		Title string `json:"title"`
	} `json:"author"`
	Category []struct {
		Title string `json:"title"`
	} `json:"category"`
	CoverImage struct {
		URL string `json:"url"`
	} `json:"cover_image"`
	Date         time.Time `json:"date"`
	ExternalLink string    `json:"external_link"`
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	URL          struct {
		URL string `json:"url"`
	} `json:"url"`
}

type rawDataResponse struct {
	List       []rawNewsEntry `json:"list"`
	TotalCount int            `json:"totalCount"`
}

// A client that allows to get official Legends of Runeterra news
//
// Source - https://playruneterra.com/en-us/news/
type NewsClient struct {
	// Available locales:
	// en-us, ko-kr, fr-fr, es-es, es-mx, de-de, it-it, pl-pl,
	// pt-br, tr-tr, ru-ru, ja-jp, en-sg, zh-tw, th-th, vi-vn
	Locale     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client NewsClient) loadPage(offset, count int) (rawDataResponse, error) {
	url := fmt.Sprintf(
		"https://playruneterra.com/api/articles?locale=%s&offset=%d&limit=%d",
		url.QueryEscape(client.Locale), offset, count,
	)

	req, err := utils.NewGETJSONRequest(url)
	if err != nil {
		return rawDataResponse{}, fmt.Errorf("can't get json content: %w", err)
	}

	var response rawDataResponse
	if err := utils.ReadJSON(client.HTTPClient, req, &response); err != nil {
		return rawDataResponse{}, fmt.Errorf("can't load news: %w", err)
	}
	if response.List == nil {
		return rawDataResponse{}, fmt.Errorf("articles response missing list")
	}

	return response, nil
}

func (client NewsClient) loadItems(count int) ([]rawNewsEntry, error) {
	page, err := client.loadPage(0, count)
	if err != nil {
		return nil, err
	}
	missingLink := func(item rawNewsEntry) bool {
		return strings.TrimSpace(item.ExternalLink) == "" && strings.TrimSpace(item.URL.URL) == ""
	}
	offset := len(page.List)
	items := slices.DeleteFunc(page.List, missingLink)
	// Without a total, only a full first page warrants one follow-up.
	more := offset < page.TotalCount || (page.TotalCount == 0 && offset == count)
	for len(items) < count && offset > 0 && more {
		next, err := client.loadPage(offset, count-len(items))
		if err != nil {
			return nil, err
		}
		if len(next.List) == 0 {
			break
		}
		offset += len(next.List)
		more = offset < page.TotalCount
		items = append(items, slices.DeleteFunc(next.List, missingLink)...)
	}
	if offset > 0 && len(items) == 0 {
		return nil, fmt.Errorf("news articles have no links")
	}
	return items[:min(count, len(items))], nil
}

func (client NewsClient) getLinkForEntry(entry rawNewsEntry) string {
	if strings.TrimSpace(entry.ExternalLink) != "" {
		return entry.ExternalLink
	}

	path := utils.ArticlePath(entry.URL.URL)
	if prefix, _, ok := strings.Cut(path, "/"); ok && strings.EqualFold(prefix, client.Locale) {
		return "https://playruneterra.com/" + path
	}
	return fmt.Sprintf("https://playruneterra.com/%s/%s", client.Locale, path)
}

func (client NewsClient) GetItems(count int) ([]NewsEntry, error) {
	if count < 0 {
		return nil, fmt.Errorf("count must not be negative")
	}
	if count == 0 {
		return []NewsEntry{}, nil
	}
	items, err := client.loadItems(count)
	if err != nil {
		return nil, err
	}

	results := make([]NewsEntry, len(items))

	for index, item := range items {
		if err := utils.ValidateArticleLink(item.ExternalLink, item.URL.URL, "playruneterra.com", client.Locale); err != nil {
			return nil, fmt.Errorf("news article %q: %w", item.Title, err)
		}
		url := client.getLinkForEntry(item)
		uid := uuid.NewMD5(uuid.NameSpaceURL, []byte(url)).String()

		authors := make([]string, len(item.Author))
		for i, author := range item.Author {
			authors[i] = author.Title
		}

		categories := make([]string, len(item.Category))
		for i, category := range item.Category {
			categories[i] = category.Title
		}

		tags := make([]string, len(item.ArticleTags))
		for i, tag := range item.ArticleTags {
			tags[i] = tag.Title
		}

		results[index] = NewsEntry{
			UID:         uid,
			Authors:     authors,
			Categories:  categories,
			Date:        item.Date,
			Description: item.Summary,
			Image:       item.CoverImage.URL,
			Tags:        tags,
			Title:       item.Title,
			URL:         url,
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Date.Before(results[j].Date)
	})

	return results, nil
}
