package lol

import (
	"net/http"

	"github.com/Antosik/rito-news/internal/serverstatus"
)

// League of Legends server status entry.
type StatusEntry serverstatus.Entry

// A client that allows to get League of Legends server status.
//
// Source - https://status.riotgames.com/lol;
type StatusClient struct {
	// Available regions and locales:
	// br1 (en-US, pt-BR); eun1 (en-US, en-GB, cs-CZ, el-GR, hu-HU, pl-PL, ro-RO);
	// euw1 (en-US, en-GB, de-DE, es-ES, fr-FR, it-IT);
	// jp1 (en-US, ja-JP); kr1 (en-US, ko-KR); la1 (en-US, es-MX); la2 (en-US, es-AR);
	// me1 (en-US, ar_AE); na1 (en-US); oc1 (en-US, en-AU); ru1 (en-US, ru-RU);
	// sg2 (en-US, en_SG, id_ID, th_TH, zh_MY); tr1 (en-US, tr-TR);
	// tw2 (en-US, zh_TW); vn2 (en-US, vi_VN);
	// pbe (en-US, cs-CZ, de-DE, el-GR, es-MX, es-ES, fr-FR, hu-HU,
	//	it-IT, ja-JP, ko-KR, pl-PL, pt-BR, ro-RO, ru-RU, tr-TR).
	// Legacy ph2 (en-US, en_PH) and th2 (en-US, th_TH) use the sg2 status feed.
	Region     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client StatusClient) feed() serverstatus.Feed[StatusEntry] {
	return serverstatus.Feed[StatusEntry]{Game: "lol", Region: client.Region, HTTPClient: client.HTTPClient}
}

// GetItems returns published updates oldest first, using English for missing translations.
func (client StatusClient) GetItems(locale string) ([]StatusEntry, error) {
	return client.feed().GetItems(locale)
}

// GetItemsForLocales fetches the status feed once for all distinct, non-empty locales.
// Each key retains its original spelling and has its own slice of updates.
func (client StatusClient) GetItemsForLocales(locales []string) (map[string][]StatusEntry, error) {
	return client.feed().GetItemsForLocales(locales)
}
