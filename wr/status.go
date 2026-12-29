package wr

import (
	"net/http"

	"github.com/Antosik/rito-news/internal/serverstatus"
)

// Wild Rift server status entry.
type StatusEntry serverstatus.Entry

// A client that allows to get Wild Rift server status.
//
// Source - https://status.riotgames.com/wildrift
type StatusClient struct {
	// Available regions:
	// br, eu, jp, kr, latam, mei, na, ru, sea
	Region     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client StatusClient) feed() serverstatus.Feed[StatusEntry] {
	return serverstatus.Feed[StatusEntry]{Game: "wildrift", Region: client.Region, HTTPClient: client.HTTPClient}
}

// GetItems returns published updates oldest first, using English for missing translations.
//
// Available locales:
// en-US, de-DE, en-GB, es-MX, es-ES, fr-FR, id-ID, it-IT, ja-JP, ko-KR,
// pl-PL, ms-MY, pt-BR, ru-RU, th-TH, tr-TR, vi-VN, zh-MY, zh-TW.
func (client StatusClient) GetItems(locale string) ([]StatusEntry, error) {
	return client.feed().GetItems(locale)
}

// GetItemsForLocales fetches the status feed once for all distinct, non-empty locales.
// Each key retains its original spelling and has its own slice of updates.
func (client StatusClient) GetItemsForLocales(locales []string) (map[string][]StatusEntry, error) {
	return client.feed().GetItemsForLocales(locales)
}
