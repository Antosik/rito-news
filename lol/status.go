package lol

import (
	"fmt"
	"net/http"
	"strings"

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

func (client StatusClient) statusURL() string {
	region := client.Region
	switch region {
	case "ph2", "th2":
		region = "sg2"
	}

	return fmt.Sprintf(
		"https://lol.secure.dyn.riotcdn.net/channels/public/x/status/%s.json",
		region,
	)
}

func (client StatusClient) loadItems(locale string) ([]serverstatus.Entry, error) {
	items, err := serverstatus.GetItems(client.HTTPClient, client.statusURL(), locale)
	if err != nil {
		return nil, fmt.Errorf("can't get items: %w", err)
	}

	return items, nil
}

func (client StatusClient) getLinkForEntry(entry serverstatus.Entry, locale string) string {
	return fmt.Sprintf(
		"https://status.riotgames.com/lol?region=%s&locale=%s&id=%s",
		client.Region,
		strings.ReplaceAll(locale, "-", "_"),
		entry.UID,
	)
}

func (client StatusClient) GetItems(locale string) ([]StatusEntry, error) {
	items, err := client.loadItems(locale)
	if err != nil {
		return nil, err
	}

	results := make([]StatusEntry, len(items))
	for index, item := range items {
		results[index] = StatusEntry{
			UID:         item.UID,
			Author:      item.Author,
			Date:        item.Date,
			Description: item.Description,
			Title:       item.Title,
			URL:         client.getLinkForEntry(items[index], locale),
		}
	}

	return results, nil
}
