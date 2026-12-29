package serverstatus

import (
	"sort"
	"strconv"
	"strings"
)

func getLocaleFromRawTranslationEntry(translations []rawTranslationEntry, locale string) string {
	locale = strings.ReplaceAll(locale, "-", "_")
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

func transformRawEntryToEntry(status rawEntry, locale string) []Entry {
	items := make([]Entry, 0, len(status.Updates))

	title := getLocaleFromRawTranslationEntry(status.Titles, locale)

	for _, update := range status.Updates {
		if !update.Publish {
			continue
		}

		items = append(items, Entry{
			UID:         strconv.Itoa(update.ID),
			Title:       title,
			Description: getLocaleFromRawTranslationEntry(update.Translations, locale),
			Author:      update.Author,
			Date:        update.CreatedAt,
			URL:         "",
		})
	}

	return items
}

func transformRawResponseToEntry(status rawResponse, locale string) []Entry {
	statuses := make([]rawEntry, 0, len(status.Incidents)+len(status.Maintenances))
	statuses = append(statuses, status.Incidents...)
	statuses = append(statuses, status.Maintenances...)

	items := make([]Entry, 0, len(statuses))

	for _, entry := range statuses {
		items = append(items, transformRawEntryToEntry(entry, locale)...)
	}

	sort.SliceStable(items, func(i, j int) bool {
		return items[i].Date.Before(items[j].Date)
	})

	return items
}
