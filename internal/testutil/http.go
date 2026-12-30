// Package testutil provides HTTP fixtures for client tests.
package testutil

import (
	"io"
	"net/http"
	"strings"
)

type transport func(*http.Request) string

func (reply transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(reply(req))),
	}, nil
}

func Client(reply func(*http.Request) string) *http.Client {
	return &http.Client{Transport: transport(reply)}
}
