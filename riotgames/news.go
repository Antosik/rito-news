package riotgames

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Antosik/rito-news/internal/utils"
	"github.com/google/uuid"
)

var (
	errMissingArticles = errors.New("missing articles in news archive")
	errInvalidArticle  = errors.New("incomplete news article")
	errNegativeCount   = errors.New("count must not be negative")
)

// RiotGames news entry.
type NewsEntry struct {
	UID         string    `json:"uid"`
	Category    string    `json:"category"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Image       string    `json:"image"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
}

// A client that allows to get official RiotGames news.
//
// Source - https://www.riotgames.com/en/news
type NewsClient struct {
	// Available locales:
	// en, id, ms, pt-br, cs, fr, de, el, hu, it, ja, ko,
	// es-419, pl, ro, ru, zh-cn, es, th, zh-hant, tr, vi
	Locale     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

type rawNewsArticle struct {
	Title       string    `json:"shortHeadline"`
	Description string    `json:"sell"`
	Category    any       `json:"category"` // Older articles use false for an absent category.
	Image       string    `json:"imgUrl"`
	Path        string    `json:"__fullUrlPath"`
	DisplayDate time.Time `json:"displayDate"`
	CreatedDate string    `json:"createdDate"`
}

type newsArchive struct {
	Article  *rawNewsArticle  `json:"article"`
	Articles []rawNewsArticle `json:"articles"`
}

func (article rawNewsArticle) valid() bool {
	return strings.HasPrefix(article.Path, "/") && len(article.Path) > 1 &&
		article.Title != "" && !article.DisplayDate.IsZero()
}

func (article rawNewsArticle) date() time.Time {
	const day = 24 * time.Hour

	// Preserve the calendar day shown by the site, even around midnight UTC.
	date, err := utils.ParseDateTimeWithLayouts(article.CreatedDate, []string{
		"02/01/2006", "Jan 2, 2006", "2006/01/02", "02.01.2006",
	})
	if err != nil {
		return article.DisplayDate.UTC().Truncate(day)
	}

	return date
}

func (client NewsClient) parseNews(r io.Reader, count int) ([]NewsEntry, error) {
	var archive newsArchive
	if err := readWidget(r, "js-newsfeed-wrapper", &archive); err != nil {
		return nil, err
	}

	if archive.Articles == nil {
		return nil, errMissingArticles
	}

	if archive.Article != nil {
		archive.Articles = append([]rawNewsArticle{*archive.Article}, archive.Articles...)
	}

	items := make([]NewsEntry, 0, min(count, len(archive.Articles)))
	seen := make(map[string]bool, cap(items))

	for _, article := range archive.Articles {
		if strings.TrimSpace(article.Path) == "" {
			continue
		}
		if !article.valid() {
			return nil, fmt.Errorf("%w %q", errInvalidArticle, article.Path)
		}

		// Escape spaces only for validation. Published IDs depend on the original URL.
		path, suffix := article.Path, ""
		if i := strings.IndexAny(path, "?#"); i >= 0 {
			path, suffix = path[:i], path[i:]
		}
		path = strings.ReplaceAll(path, " ", "%20") + suffix
		if err := utils.ValidateArticleLink("", path, riotHost, client.Locale); err != nil {
			return nil, fmt.Errorf("news article %q: %w", article.Title, err)
		}

		if seen[article.Path] {
			continue
		}

		seen[article.Path] = true

		url := riotURL + "/" + client.Locale + article.Path
		category, _ := article.Category.(string)
		items = append(items, NewsEntry{
			UID:         uuid.NewMD5(uuid.NameSpaceURL, []byte(url)).String(),
			Category:    category,
			Date:        article.date(),
			Description: article.Description,
			Image:       article.Image,
			Title:       article.Title,
			URL:         url,
		})

		if len(items) == count {
			break
		}
	}

	if len(archive.Articles) > 0 && len(items) == 0 {
		return nil, errInvalidArticle
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Date.Before(items[j].Date)
	})

	return items, nil
}

func (client NewsClient) GetItems(count int) ([]NewsEntry, error) {
	if count < 0 {
		return nil, errNegativeCount
	}

	if count == 0 {
		return []NewsEntry{}, nil
	}

	link, err := pageLink(client.HTTPClient, client.Locale, ".whats-happening__cta")
	if err != nil {
		return nil, err
	}

	body, err := utils.OpenHTML(client.HTTPClient, link)
	if err != nil {
		return nil, fmt.Errorf("can't load news archive: %w", err)
	}
	defer body.Close()

	return client.parseNews(body, count)
}
