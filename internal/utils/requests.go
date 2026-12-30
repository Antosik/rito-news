package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const UserAgent = "Antosik/rito-news (https://github.com/Antosik/rito-news)"

const (
	requestTimeout = 30 * time.Second
	maxJSONSize    = 8 << 20
	// The English Riot Games archive alone exceeds 17 MB after decompression.
	maxHTMLSize = 32 << 20
)

var (
	errHTTPStatus     = errors.New("unsuccessful HTTP response")
	defaultHTTPClient = &http.Client{Timeout: requestTimeout}
)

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
func OpenHTML(client *http.Client, url string) (io.ReadCloser, error) {
	req, err := NewGETRequest(url)
	if err != nil {
		return nil, err
	}

	return openResponse(client, req, maxHTMLSize)
}

func openResponse(client *http.Client, req *http.Request, limit int64) (io.ReadCloser, error) {
	if client == nil {
		client = defaultHTTPClient
	}
	res, err := client.Do(req) // #nosec G704 -- callers build requests against fixed Riot origins.
	if err != nil {
		return nil, fmt.Errorf("unsuccessful request: %w", err)
	}

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		res.Body.Close()

		return nil, fmt.Errorf("%w: GET %s%s: %d", errHTTPStatus, req.URL.Host, req.URL.Path, res.StatusCode)
	}

	if res.ContentLength > limit {
		res.Body.Close()

		return nil, &http.MaxBytesError{Limit: limit}
	}

	// Limit decoded bytes even for chunked and gzip-encoded responses.
	return http.MaxBytesReader(nil, res.Body, limit), nil
}

// ReadJSON requires a complete response containing exactly one JSON value.
func ReadJSON(client *http.Client, req *http.Request, dst any) error {
	body, err := openResponse(client, req, maxJSONSize)
	if err != nil {
		return err
	}
	defer body.Close()

	data, err := io.ReadAll(body)
	if err != nil {
		return fmt.Errorf("can't read JSON response: %w", err)
	}

	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("can't decode JSON response: %w", err)
	}

	return nil
}

func RunGETHTMLRequest(client *http.Client, url string) (string, error) {
	body, err := OpenHTML(client, url)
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
