package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

func LoadEsportsArticles[T any](client *http.Client, host, channel string, count int) ([]T, error) {
	const extensions = `{"persistedQuery":{"version":1,"sha256Hash":` +
		`"790cc5ed50dd93011f92b3ed1bfcb98c70b5353f5fb718e90590e08a2e9124ff"}}`
	const variables = `{"limit":%d,"offset":0,"sort":[{"publishingDates":{"displayedPublishDate":"DESC"}}],` +
		`"where":{"channel":{"_ref":{"eq":%s}}}}`

	encoded, err := json.Marshal(channel)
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
			AllArticle []T `json:"allArticle"`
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

	items := response.Data.AllArticle
	return items[:min(count, len(items))], nil
}
