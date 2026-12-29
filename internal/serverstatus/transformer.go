package serverstatus

import (
	"slices"
	"strconv"
	"strings"
)

func translationFor(translations []rawTranslationEntry, locale string) string {
	var fallback string

	for _, translation := range translations {
		if strings.TrimSpace(translation.Content) == "" {
			continue
		}
		translationLocale := strings.ReplaceAll(translation.Locale, "-", "_")
		if strings.EqualFold(translationLocale, locale) {
			return translation.Content
		}
		if fallback == "" && strings.EqualFold(translationLocale, "en_US") {
			fallback = translation.Content
		}
	}

	return fallback
}

func (feed Feed[T]) localize(status rawResponse, locale string) []T {
	locale = strings.ReplaceAll(locale, "-", "_")
	link := "https://status.riotgames.com/" + feed.Game + "?region=" + feed.Region + "&locale=" + locale + "&id="
	items := make([]T, 0, len(status.Incidents)+len(status.Maintenances))
	for _, group := range [][]rawEntry{status.Incidents, status.Maintenances} {
		for _, entry := range group {
			title := translationFor(entry.Titles, locale)
			for _, update := range entry.Updates {
				if !update.Publish {
					continue
				}
				id := strconv.Itoa(update.ID)
				items = append(items, T{
					UID:         id,
					Title:       title,
					Description: translationFor(update.Translations, locale),
					Author:      update.Author,
					Date:        update.CreatedAt,
					URL:         link + id,
				})
			}
		}
	}

	slices.SortStableFunc(items, func(a, b T) int {
		return Entry(a).Date.Compare(Entry(b).Date)
	})

	return items
}
