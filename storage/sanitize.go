package storage

import (
	"net/url"
	"path/filepath"
	"strings"
)

const defaultName = "default"

// SanitizeName validates strings for use as filename.
func SanitizeName(input, extraChars string, maxLength int) string {
	input, err := url.QueryUnescape(input)
	if err != nil {
		return defaultName
	}
	input = strings.TrimSpace(input)

	if input == "" ||
		strings.Contains(strings.ToLower(input), "data:") {
		return defaultName
	}

	input = strings.ReplaceAll(input, `\`, `/`)
	f := filepath.Base(input)

	if f == "." || f == ".." {
		return defaultName
	}

	f = strings.TrimSpace(removeInvalidChars(f, extraChars))

	ext := filepath.Ext(f)
	base := strings.TrimSuffix(f, ext)
	if base == "" {
		base = defaultName
	}

	name := truncateName(base, ext, maxLength)
	if name == ".." || name == filepath.Ext(name) {
		return defaultName
	}

	return name
}

// removeInvalidChars removes all invalid characters.
func removeInvalidChars(filename string, allowed string) string {
	var result strings.Builder

	for _, char := range filename {
		if (char >= '0' && char <= '9') ||
			(char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			isAllowedChar(char, allowed) {
			result.WriteRune(char)
		}
	}

	return result.String()
}

// truncateName trims a filename string to max size,
// shortening the base first to keep the extension.
func truncateName(base string, ext string, maxLength int) string {
	if maxLength <= 0 {
		return defaultName
	}

	name := base + ext
	if len(name) <= maxLength {
		return name
	}

	if room := maxLength - len(ext); room > 0 {
		return strings.TrimSpace(base[:room]) + ext
	}

	return strings.TrimSpace(name[:maxLength])
}

// isAllowedChar returns true if a character is allowed.
func isAllowedChar(r rune, allowed string) bool {
	return strings.ContainsRune(allowed, r)
}
