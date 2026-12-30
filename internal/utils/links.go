package utils

import (
	"fmt"
	"net/url"
	"strings"
	"unicode"
)

// ParseArticleLink checks the destination without re-encoding the URL used for the article UID.
func ParseArticleLink(raw, host, locale string) (*url.URL, error) {
	if strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
		return nil, fmt.Errorf("unescaped space in article URL %q", raw)
	}
	link, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid article URL: %w", err)
	}
	if _, err := url.QueryUnescape(link.RawQuery); err != nil {
		return nil, fmt.Errorf("invalid article query: %w", err)
	}
	if link.IsAbs() {
		if (link.Scheme != "https" && link.Scheme != "http") || link.Hostname() == "" {
			return nil, fmt.Errorf("expected an HTTP(S) URL, got %q", raw)
		}
	} else if strings.HasPrefix(raw, "//") || strings.Trim(link.Path, "/ ") == "" {
		return nil, fmt.Errorf("invalid article path %q", raw)
	}

	path := strings.Trim(link.Path, "/")
	local := !link.IsAbs() || strings.EqualFold(link.Hostname(), host)
	if local && (strings.EqualFold(path, "news") || strings.EqualFold(path, locale+"/news")) {
		return nil, fmt.Errorf("link points to the news index: %q", raw)
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "." || part == ".." || strings.Contains(part, `\`) {
			return nil, fmt.Errorf("invalid article path %q", raw)
		}
	}
	return link, nil
}

// ValidateArticleLink checks sources that supply separate URL and path fields.
func ValidateArticleLink(external, path, host, locale string) error {
	external = strings.TrimSpace(external)
	if external != "" {
		path = external
	}
	link, err := ParseArticleLink(path, host, locale)
	if err != nil {
		return err
	}
	if link.IsAbs() != (external != "") {
		return fmt.Errorf("unexpected article link %q", path)
	}
	return nil
}

// ArticlePath keeps the trailing slash before any query or fragment.
func ArticlePath(link string) string {
	suffix := ""
	if i := strings.IndexAny(link, "?#"); i >= 0 {
		link, suffix = link[:i], link[i:]
	}
	return TrimSlashes(link) + "/" + suffix
}
