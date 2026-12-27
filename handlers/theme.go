package handlers

import (
	"net/http"
	"slices"
	"time"

	"github.com/drduh/gone/auth"
	"github.com/drduh/gone/util"
)

const autoTheme = "auto"

// getDefaultTheme returns a default theme, based on
// the current time if set to automatically theme.
func getDefaultTheme(theme string) string {
	if theme != autoTheme {
		return theme
	}

	if util.IsDaytimeAt(time.Now()) {
		return "light"
	}

	return "dark"
}

// getTheme returns the picked theme, saving a new pick in a cookie.
func getTheme(w http.ResponseWriter, r *http.Request,
	defaultTheme, id string, t time.Duration, themes []string) string {
	formContent := r.FormValue(formFieldTheme)
	if formContent != "" {
		theme := formContent
		if !slices.Contains(themes, theme) {
			theme = getDefaultTheme(autoTheme)
		}

		http.SetCookie(w, auth.NewCookie(theme, id, t, auth.IsTLS(r)))

		return theme
	}

	cookie, err := r.Cookie(id)
	if err != nil || cookie.Value == "" {
		return defaultTheme
	}

	return cookie.Value
}
