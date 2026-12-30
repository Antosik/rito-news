package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type EsportsArticle struct {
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

func LoadEsportsArticles(client *http.Client, host, game, locale string, count int) ([]EsportsArticle, error) {
	const extensions = `{"persistedQuery":{"version":1,"sha256Hash":` +
		`"790cc5ed50dd93011f92b3ed1bfcb98c70b5353f5fb718e90590e08a2e9124ff"}}`
	const variables = `{"limit":%d,"offset":0,"sort":[{"publishingDates":{"displayedPublishDate":"DESC"}}],` +
		`"where":{"channel":{"_ref":{"eq":%s}}}}`

	encoded, err := json.Marshal("channel." + game + "_esports_website." + locale)
	if err != nil {
		return nil, fmt.Errorf("can't encode esports channel: %w", err)
	}

	query := url.Values{
		"operationName": {"LoadMoreNewsList"},
		"variables":     {fmt.Sprintf(variables, count, encoded)},
		"extensions":    {extensions},
	}
	req, err := NewGETJSONRequest("https://" + host + "/api/gql?" + query.Encode())
	if err != nil {
		return nil, err
	}

	req.Header.Set("Apollographql-Client-Name", "Esports Web")
	req.Header.Set("Apollographql-Client-Version", "0c4923c")
	req.Header.Set("Content-Type", "application/json")

	var response struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
		Data struct {
			AllArticle []EsportsArticle `json:"allArticle"`
		} `json:"data"`
	}
	if err := ReadJSON(client, req, &response); err != nil {
		return nil, fmt.Errorf("can't load esports news: %w", err)
	}
	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("esports GraphQL error: %s", response.Errors[0].Message)
	}
	if response.Data.AllArticle == nil {
		return nil, fmt.Errorf("esports GraphQL response missing allArticle")
	}

	articles := response.Data.AllArticle
	items := articles[:0]
	for _, article := range articles {
		if strings.TrimSpace(article.ExternalURL) == "" {
			article.ExternalURL = ""
		}
		if article.ExternalURL == "" && strings.TrimSpace(article.Path.Current) == "" {
			continue
		}

		// Some Riot slugs end in spaces. Keep them in the published URL and UID.
		path := article.Path.Current
		if !strings.ContainsAny(path, "?#") {
			path = strings.TrimRight(path, " ")
		}
		if err := ValidateArticleLink(article.ExternalURL, path, host, locale); err != nil {
			return nil, fmt.Errorf("esports article %q: %w", article.ExternalTitle, err)
		}

		items = append(items, article)
		if len(items) == count {
			break
		}
	}
	if len(articles) > 0 && len(items) == 0 {
		return nil, fmt.Errorf("esports articles have no links")
	}
	return items, nil
}
