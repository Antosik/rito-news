package val

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/Antosik/rito-news/internal/utils"
	"github.com/google/uuid"
)

// VALORANT esports news entry.
type EsportsEntry struct {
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

type rawEsportsEntry struct {
	ID      string `json:"_id"`
	Authors []struct {
		Title string `json:"externalTitle"`
	} `json:"authors"`
	BannerMedia struct {
		SanityImage struct {
			Asset struct {
				URL string `json:"url"`
			} `json:"asset"`
		} `json:"sanityImage"`
	} `json:"bannerMedia"`
	Description   string `json:"description"`
	ExternalTitle string `json:"externalTitle"`
	ExternalURL   string `json:"externalUrl"`
	Path          struct {
		Current string `json:"current"`
	} `json:"path"`
	PublishingDates struct {
		DisplayedPublishDate time.Time `json:"displayedPublishDate"`
	} `json:"publishingDates"`
}

// A client that allows to get VALORANT esports news.
//
// Source - https://valorantesports.com/news
type EsportsClient struct {
	// Available locales:
	// en-us, en-gb, en-au, de-de, es-es, es-mx, fr-fr, it-it, pl-pl,
	// pt-br, ru-ru, tr-tr, ja-jp, ko-kr, zh-tw, th-th, en-ph, en-sg
	// id-id, vi-vn
	Locale     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client EsportsClient) getLinkForEntry(entry rawEsportsEntry) string {
	if entry.ExternalURL != "" {
		return entry.ExternalURL
	}

	return "https://valorantesports.com/" + utils.TrimSlashes(entry.Path.Current)
}

func (client EsportsClient) GetItems(count int) ([]EsportsEntry, error) {
	if count < 0 {
		return nil, fmt.Errorf("count must not be negative")
	}
	if count == 0 {
		return []EsportsEntry{}, nil
	}

	channel := "channel.valorant_esports_website." + client.Locale
	items, err := utils.LoadEsportsArticles[rawEsportsEntry](client.HTTPClient, "valorantesports.com", channel, count)
	if err != nil {
		return nil, err
	}

	results := make([]EsportsEntry, len(items))

	for index, item := range items {
		url := client.getLinkForEntry(item)
		uid := uuid.NewMD5(uuid.NameSpaceURL, []byte(url)).String()

		authors := make([]string, len(item.Authors))
		for i, author := range item.Authors {
			authors[i] = author.Title
		}

		categories := make([]string, 0)
		tags := make([]string, 0)

		results[index] = EsportsEntry{
			UID:         uid,
			Authors:     authors,
			Categories:  categories,
			Date:        item.PublishingDates.DisplayedPublishDate,
			Description: item.Description,
			Image:       item.BannerMedia.SanityImage.Asset.URL,
			Tags:        tags,
			Title:       item.ExternalTitle,
			URL:         url,
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Date.Before(results[j].Date)
	})

	return results, nil
}
