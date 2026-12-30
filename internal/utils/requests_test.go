package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Antosik/rito-news/internal/testutil"
)

func TestResponseStatus(t *testing.T) {
	t.Parallel()

	for _, status := range []int{http.StatusNotFound, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, `{"articles":[]}`)
			}))
			defer server.Close()

			req, err := NewGETJSONRequest(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, htmlErr := RunGETHTMLRequest(nil, server.URL)
			for _, err := range []error{htmlErr, ReadJSON(nil, req, new(any))} {
				if !errors.Is(err, errHTTPStatus) || !strings.Contains(err.Error(), strconv.Itoa(status)) {
					t.Errorf("expected HTTP %d, got %v", status, err)
				}
			}
		})
	}
}

func TestResponseSize(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/chunked" {
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Error(err)
			}
		}
		fmt.Fprint(w, "12345")
	}))
	defer server.Close()

	open := func(path string, limit int64) (io.ReadCloser, error) {
		req, err := NewGETRequest(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		return openResponse(nil, req, limit)
	}
	var tooLarge *http.MaxBytesError
	if _, err := open("/", 4); !errors.As(err, &tooLarge) || tooLarge.Limit != 4 {
		t.Fatalf("expected rejection by Content-Length, got %v", err)
	}
	body, err := open("/", 5)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if data, err := io.ReadAll(body); string(data) != "12345" || err != nil {
		t.Fatalf("at limit: %q, %v", data, err)
	}
	chunked, err := open("/chunked", 4)
	if err != nil {
		t.Fatal(err)
	}
	defer chunked.Close()
	if data, err := io.ReadAll(chunked); string(data) != "1234" || !errors.As(err, &tooLarge) {
		t.Fatalf("chunked: %q, %v", data, err)
	}
}

func TestReadJSON(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{`["ok"]`, `<html>error</html>`, `["partial"`, `["ok"] []`} {
		client := testutil.Client(func(r *http.Request) string {
			if r.UserAgent() != UserAgent || r.Header.Get("Accept") != "application/json" {
				t.Error("missing JSON request headers")
			}
			return payload
		})
		req, err := NewGETJSONRequest("https://example.test")
		if err != nil {
			t.Fatal(err)
		}
		var result []string
		err = ReadJSON(client, req, &result)
		if payload == `["ok"]` {
			if err != nil || !slices.Equal(result, []string{"ok"}) {
				t.Errorf("ReadJSON(%s): %v, %v", payload, result, err)
			}
		} else if err == nil {
			t.Errorf("ReadJSON(%s): %v, %v", payload, result, err)
		}
	}
}

func TestHTTPClientTimeout(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer server.Close()

	const timeout = 100 * time.Millisecond
	client := &http.Client{Timeout: timeout}
	if _, err := RunGETHTMLRequest(client, server.URL); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected client timeout, got %v", err)
	}
	if client.Timeout != timeout || defaultHTTPClient.Timeout != 30*time.Second {
		t.Fatalf("timeouts: custom %v, default %v", client.Timeout, defaultHTTPClient.Timeout)
	}
}
