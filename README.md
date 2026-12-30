# rito-news

[![Go Reference](https://pkg.go.dev/badge/github.com/Antosik/rito-news.svg)](https://pkg.go.dev/github.com/Antosik/rito-news) [![Go Report Card](https://goreportcard.com/badge/github.com/Antosik/rito-news)](https://goreportcard.com/report/github.com/Antosik/rito-news)

Go clients for official Riot Games news, esports articles, server status and job listings.

## Installation

Requires Go 1.26 or later.

```sh
go get github.com/Antosik/rito-news/lol
```

## How to use

```go
package main

import (
	"fmt"

	"github.com/Antosik/rito-news/lol"
)

func main() {
	client := lol.NewsClient{Locale: "ru-ru"}
	items, err := client.GetItems(10)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, item := range items {
		fmt.Println(item.Title, item.URL)
	}
}
```

For news and esports, `GetItems(count)` returns up to `count` articles. Zero returns an empty slice without a request. Negative counts return an error.

### Custom HTTP client

By default, each request times out after 30 seconds. Set `HTTPClient` on any client to use your own `*http.Client` unchanged, including a zero timeout.

```go
client := lol.NewsClient{
	Locale:     "en-us",
	HTTPClient: &http.Client{Timeout: 10 * time.Second},
}
```

Use named fields when upgrading: `lol.NewsClient{Locale: "en-us"}` replaces `lol.NewsClient{"en-us"}`.

### Server status in multiple languages

`GetItemsForLocales` fetches a region once for all requested locales.

```go
client := lol.StatusClient{Region: "sg2"}
items, err := client.GetItemsForLocales([]string{"en_SG", "id_ID", "th_TH"})
if err != nil {
	fmt.Println(err)
	return
}
for _, item := range items["th_TH"] {
	fmt.Println(item.Title, item.Description)
}
```

## Supported Services

-   League of Legends ([examples](https://github.com/Antosik/rito-news/blob/main/examples/lol/main.go))
    -   [News](https://www.leagueoflegends.com/en-us/news/)
    -   [Esports](https://lolesports.com/news)
    -   [Server status](https://status.riotgames.com/lol?region=na1&locale=en_US)
-   Legends of Runeterra ([examples](https://github.com/Antosik/rito-news/blob/main/examples/lor/main.go))
    -   [News](https://playruneterra.com/en-us/news/)
    -   [Server status](https://status.riotgames.com/lor?region=europe&locale=en_US)
-   Riot Games ([examples](https://github.com/Antosik/rito-news/blob/main/examples/riotgames/main.go))
    -   [News](https://www.riotgames.com/en/news)
    -   [Jobs](https://www.riotgames.com/en/work-with-us)
-   Teamfight Tactics ([examples](https://github.com/Antosik/rito-news/tree/main/examples/tft/main.go))
    -   [News](https://teamfighttactics.leagueoflegends.com/en-us/news/)
-   VALORANT ([examples](https://github.com/Antosik/rito-news/tree/main/examples/val/main.go))
    -   [News](https://playvalorant.com/en-us/news/)
    -   [Esports](https://valorantesports.com/news)
    -   [Server status](https://status.riotgames.com/valorant?region=na&locale=en_US)
-   Wild Rift ([examples](https://github.com/Antosik/rito-news/blob/main/examples/wr/main.go))
    -   [News](https://wildrift.leagueoflegends.com/en-us/news/)
    -   [Server status](https://status.riotgames.com/wildrift?region=na&locale=en_US)

## Tests

```sh
go test -race ./...
go test -tags=integration -count=1 ./integration  # Calls live Riot services
```

## Attribution
This service isn't developed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, or Wild Rift. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift and Riot Games are trademarks or registered trademarks of Riot Games, Inc. League of Legends, Legends of Runeterra, Teamfight Tactics, VALORANT, Wild Rift (c) Riot Games, Inc.
