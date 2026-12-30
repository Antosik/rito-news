package riotgames

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/Antosik/rito-news/internal/utils"
	"github.com/google/uuid"
)

// Riot Games office entry.
type JobsOfficeEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	More string `json:"more"`
	URL  string `json:"url"`
}

// Riot Games craft entry.
type JobsCraftEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	More string `json:"more"`
}

// Riot Games jobs entry.
type JobsEntry struct {
	UID      string          `json:"uid"`
	Craft    JobsCraftEntry  `json:"craft"`
	Office   JobsOfficeEntry `json:"office"`
	Products string          `json:"products"`
	Title    string          `json:"title"`
	URL      string          `json:"url"`
}

type rawJobsEntry struct {
	Craft    string `json:"craft"`
	CraftID  string `json:"craftId"`
	Office   string `json:"office"`
	OfficeID string `json:"officeId"`
	Products string `json:"products"`
	Title    string `json:"title"`
	URL      string `json:"url"`
}

type rawJobsResponse struct {
	Jobs []rawJobsEntry `json:"jobs"`
}

// A client that allows to get a list of available vacancies in Riot games.
//
// Source - https://www.riotgames.com/en/work-with-us
type JobsClient struct {
	// Available locales:
	// en, id, ms, pt-br, cs, fr, de, el, hu, it, ja, ko,
	// es-419, pl, ro, ru, zh-cn, es, th, zh-hant, tr, vi
	Locale     string
	HTTPClient *http.Client `json:"-"` // If nil, requests time out after 30 seconds.
}

func (client JobsClient) GetItems() ([]JobsEntry, error) {
	link, err := pageLink(client.HTTPClient, client.Locale, ".careers__cta")
	if err != nil {
		return nil, err
	}

	body, err := utils.OpenHTML(client.HTTPClient, link)
	if err != nil {
		return nil, fmt.Errorf("can't load jobs: %w", err)
	}
	defer body.Close()

	return client.parseJobs(body, link)
}

func (client JobsClient) parseJobs(body io.Reader, link string) ([]JobsEntry, error) {
	var response rawJobsResponse
	if err := readWidget(body, "js-job-list-wrapper", &response); err != nil {
		return nil, err
	}

	if response.Jobs == nil {
		return nil, fmt.Errorf("missing jobs array in jobs response")
	}

	results := make([]JobsEntry, len(response.Jobs))
	for i, entry := range response.Jobs {
		path := strings.TrimPrefix(entry.URL, riotURL+"/")
		path = strings.TrimPrefix(utils.TrimSlashes(path), client.Locale+"/")
		if !strings.HasPrefix(path, "j/") || len(path) <= len("j/") || strings.TrimSpace(entry.Title) == "" {
			return nil, fmt.Errorf("invalid job at index %d: %q", i, entry.URL)
		}
		if _, err := utils.ParseArticleLink(path, riotHost, client.Locale); err != nil {
			return nil, fmt.Errorf("invalid job at index %d: %w", i, err)
		}

		url := riotURL + "/" + client.Locale + "/" + path
		uid := uuid.NewMD5(uuid.NameSpaceURL, []byte(url)).String()

		results[i] = JobsEntry{
			UID: uid,
			Craft: JobsCraftEntry{
				ID:   entry.CraftID,
				Name: entry.Craft,
				More: fmt.Sprintf("%s#craft=%s", link, entry.CraftID),
			},
			Office: JobsOfficeEntry{
				ID:   entry.OfficeID,
				Name: entry.Office,
				More: fmt.Sprintf("%s#office=%s", link, entry.OfficeID),
				URL:  fmt.Sprintf("https://www.riotgames.com/%s/o/%s", client.Locale, entry.OfficeID),
			},
			Products: entry.Products,
			Title:    entry.Title,
			URL:      url,
		}
	}

	return results, nil
}
