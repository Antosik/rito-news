package utils

import "slices"

// Unique removes duplicates from a small slice in place, keeping the first occurrence.
func Unique[T comparable](items []T) []T {
	result := items[:0]
	for _, item := range items {
		if !slices.Contains(result, item) {
			result = append(result, item)
		}
	}
	clear(items[len(result):])
	return result
}
