package tft

import (
	"fmt"
	"net/http"

	"github.com/Antosik/rito-news/internal/nextjsnews"
)

// Teamfight Tactics news entry.
type NewsEntry = nextjsnews.Item

// A client that allows to get official Teamfight Tactics news.
//
// Source - https://teamfighttactics.leagueoflegends.com/
type NewsClient struct {
	// Available locales:
	// en-us, en-gb, de-de, es-es, fr-fr, it-it, en-au, pl-pl, ru-ru,
	// el-gr, ro-ro, hu-hu, cs-cz, es-mx, pt-br, tr-tr, ko-kr, ja-jp,
	// en-sg, en-ph, zh-tw, vi-vn, th-th, ar-ae, id-id
	Locale     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client NewsClient) GetItems(count int) ([]NewsEntry, error) {
	parser := nextjsnews.Parser{
		BaseURL:    "https://teamfighttactics.leagueoflegends.com",
		Locale:     client.Locale,
		HTTPClient: client.HTTPClient,
	}

	items, err := parser.GetItems(count)
	if err != nil {
		return nil, fmt.Errorf("can't get news items: %w", err)
	}

	return items, nil
}
