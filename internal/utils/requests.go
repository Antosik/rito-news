package utils

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const UserAgent = "Antosik/rito-news (https://github.com/Antosik/rito-news)"

const requestTimeout = 30 * time.Second

var errHTTPStatus = errors.New("unsuccessful HTTP response")

func NewGETRequest(url string) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("can't create request: %w", err)
	}

	req.Header.Set("User-Agent", UserAgent)

	return req, nil
}

func NewGETJSONRequest(url string) (*http.Request, error) {
	req, err := NewGETRequest(url)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	return req, nil
}

// OpenHTML returns the response body for streaming parsers. The caller must close it.
func OpenHTML(url string) (io.ReadCloser, error) {
	req, err := NewGETRequest(url)
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{Timeout: requestTimeout} //nolint:exhaustruct

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unsuccessful request: %w", err)
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		res.Body.Close()

		return nil, fmt.Errorf("%w: GET %s: %s", errHTTPStatus, url, res.Status)
	}

	return res.Body, nil
}

func RunGETHTMLRequest(url string) (string, error) {
	body, err := OpenHTML(url)
	if err != nil {
		return "", err
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("can't decode response: %w", err)
	}

	return string(data), nil
}
