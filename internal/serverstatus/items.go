// Package serverstatus loads and localizes Riot Games status updates.
package serverstatus

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Antosik/rito-news/internal/utils"
)

type Entry = struct {
	UID         string    `json:"uid"`
	Author      string    `json:"author"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
}

// Feed keeps each game's public StatusEntry type while sharing the CDN format.
type Feed[T ~Entry] struct {
	Game       string
	Region     string
	HTTPClient *http.Client
}

type rawTranslationEntry struct {
	Content string `json:"content"`
	Locale  string `json:"locale"`
}

type rawUpdateEntry struct {
	UpdatedAt    time.Time             `json:"updated_at"`
	Publish      bool                  `json:"publish"`
	Translations []rawTranslationEntry `json:"translations"`
	CreatedAt    time.Time             `json:"created_at"`
	Author       string                `json:"author"`
	ID           int                   `json:"id"`
}

type rawEntry struct {
	Titles  []rawTranslationEntry `json:"titles"`
	Updates []rawUpdateEntry      `json:"updates"`
}

type rawResponse struct {
	Maintenances []rawEntry `json:"maintenances"`
	Incidents    []rawEntry `json:"incidents"`
}

func (feed Feed[T]) load() (rawResponse, error) {
	game, region := feed.Game, feed.Region
	if game == "lor" {
		game = "bacon"
	}
	if game == "lol" && (region == "ph2" || region == "th2") {
		region = "sg2"
	}
	endpoint := fmt.Sprintf("https://%s.secure.dyn.riotcdn.net/channels/public/x/status/%s.json", game, region)
	req, err := utils.NewGETJSONRequest(endpoint)
	if err != nil {
		return rawResponse{}, fmt.Errorf("can't create status request: %w", err)
	}

	var response rawResponse
	if err := utils.ReadJSON(feed.HTTPClient, req, &response); err != nil {
		return rawResponse{}, fmt.Errorf("can't load %s status for %s: %w", feed.Game, feed.Region, err)
	}

	if response.Incidents == nil || response.Maintenances == nil {
		return rawResponse{}, fmt.Errorf("invalid status response: expected incidents and maintenances arrays")
	}

	return response, nil
}

func (feed Feed[T]) GetItems(locale string) ([]T, error) {
	response, err := feed.load()
	if err != nil {
		return nil, err
	}
	return feed.localize(response, locale), nil
}

func (feed Feed[T]) GetItemsForLocales(locales []string) (map[string][]T, error) {
	items := make(map[string][]T, len(locales))
	for _, locale := range locales {
		if locale != "" {
			items[locale] = nil
		}
	}
	if len(items) == 0 {
		return items, nil
	}
	response, err := feed.load()
	if err != nil {
		return nil, err
	}
	for locale := range items {
		items[locale] = feed.localize(response, locale)
	}
	return items, nil
}
