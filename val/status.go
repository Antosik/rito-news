package val

import (
	"net/http"

	"github.com/Antosik/rito-news/internal/serverstatus"
)

// VALORANT server status entry.
type StatusEntry serverstatus.Entry

// A client that allows to get VALORANT server status.
//
// Source - https://status.riotgames.com/valorant
type StatusClient struct {
	// Available regions:
	// ap, br, eu, kr, latam, na, pbe
	Region     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client StatusClient) feed() serverstatus.Feed[StatusEntry] {
	return serverstatus.Feed[StatusEntry]{Game: "valorant", Region: client.Region, HTTPClient: client.HTTPClient}
}

// GetItems returns published updates oldest first, using English for missing translations.
//
// Available locales:
// en-US, ar-AE, de-DE, es-ES, es-MX, fr-FR, id-ID, it-IT, ja-JP,
// ko-KR, pl-PL, pt-BR, ru-RU, tr-TR, th-TH, vi-VN, zh-TW.
func (client StatusClient) GetItems(locale string) ([]StatusEntry, error) {
	return client.feed().GetItems(locale)
}

// GetItemsForLocales fetches the status feed once for all distinct, non-empty locales.
// Each key retains its original spelling and has its own slice of updates.
func (client StatusClient) GetItemsForLocales(locales []string) (map[string][]StatusEntry, error) {
	return client.feed().GetItemsForLocales(locales)
}
