package lol

import (
	"testing"

	"github.com/Antosik/rito-news/internal/serverstatus"
)

func TestStatusRegionRouting(t *testing.T) {
	tests := map[string]string{
		"ph2": "sg2",
		"th2": "sg2",
		"sg2": "sg2",
		"me1": "me1",
		"tw2": "tw2",
	}
	for region, cdnRegion := range tests {
		t.Run(region, func(t *testing.T) {
			client := StatusClient{Region: region}
			wantCDN := "https://lol.secure.dyn.riotcdn.net/channels/public/x/status/" + cdnRegion + ".json"
			if url := client.statusURL(); url != wantCDN {
				t.Errorf("CDN URL = %q; want %q", url, wantCDN)
			}
			wantLink := "https://status.riotgames.com/lol?region=" + region + "&locale=en_PH&id=42"
			if url := client.getLinkForEntry(serverstatus.Entry{UID: "42"}, "en-PH"); url != wantLink {
				t.Errorf("public URL = %q; want %q", url, wantLink)
			}
		})
	}
}
