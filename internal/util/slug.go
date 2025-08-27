package util

import (
	"regexp"
	"strings"
)

// ToSlug converts a string into a URL-friendly slug.
// It converts to lowercase, replaces spaces with hyphens, and removes invalid characters.
func ToSlug(s string) string {
	// Convert to lowercase
	slug := strings.ToLower(s)
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove all characters that are not alphanumeric or a hyphen
	reg := regexp.MustCompile("[^a-z0-9-]+")
	slug = reg.ReplaceAllString(slug, "")
	return slug
}
