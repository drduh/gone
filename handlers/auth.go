package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/drduh/gone/auth"
	"github.com/drduh/gone/config"
)

// AuthRequest returns an allowed, parsed HTTP Request,
// rejecting unauthenticated and unauthorized attempts.
func AuthRequest(
	w http.ResponseWriter,
	r *http.Request,
	app *config.App,
) *Request {
	req := parseRequest(r)

	if !checkAuthorized(app, w, r) {
		app.Log.Error(app.RateLimit,
			"limit", app.ReqsPerMinute,
			"user", req)
		return nil
	}

	if !parseBody(w, r, app, req) {
		return nil
	}

	if !checkAuthenticated(app, w, r) {
		app.Log.Error(app.Deny,
			"field", app.Basic.Field,
			"user", req)
		return nil
	}

	app.Log.Debug("authenticated request",
		"req", req)

	return req
}

func checkAuthorized(
	app *config.App,
	w http.ResponseWriter,
	r *http.Request) bool {
	if !app.Authorize(clientAddr(r), app.ReqsPerMinute) {
		auth.ApplyTarpit()
		w.Header().Set("Retry-After",
			strconv.Itoa(app.RetryAfter(clientAddr(r))))
		Deny(w, http.StatusTooManyRequests, app.RateLimit)
		return false
	}

	return true
}

func checkAuthenticated(
	app *config.App,
	w http.ResponseWriter,
	r *http.Request) bool {
	if !isAuthenticated(app, r) {
		auth.ApplyTarpit()
		Deny(w, http.StatusForbidden, app.Deny)
		return false
	}

	return true
}

// getToken reads the token from the request header, or
// posted form value (body already parsed by parseBody).
func getToken(field string, r *http.Request) []byte {
	value := r.Header.Get(field)

	if value == "" {
		value = r.PostFormValue(field)
	}

	return []byte(strings.TrimSpace(value))
}

// isAuthenticated returns true if authentication for a route
// is configured and required.
func isAuthenticated(app *config.App, r *http.Request) bool {
	reqs := map[string]bool{
		app.Assets:        app.Require.Assets,
		app.Clear:         app.Require.Clear,
		app.Download:      app.Require.Download,
		app.List:          app.Require.List,
		app.Message:       app.Require.Message,
		app.MessageAdd:    app.Require.MessageAdd,
		app.MessageClear:  app.Require.MessageClear,
		app.MessageDelete: app.Require.MessageDelete,
		app.MessageGet:    app.Require.MessageGet,
		app.Random:        app.Require.Random,
		app.Root:          app.Require.Root,
		app.Static:        app.Require.Static,
		app.Status:        app.Require.Status,
		app.Upload:        app.Require.Upload,
		app.UserInfo:      app.Require.UserInfo,
		app.UserRemask:    app.Require.UserRemask,
		app.WallModify:    app.Require.Wall,
	}

	path := patternPath(r.Pattern)
	required, exists := reqs[path]

	if !exists {
		app.Log.Debug("auth deny",
			"reason", "no policy",
			"path", path)
		return false
	}

	if !required {
		app.Log.Debug("auth pass",
			"reason", "not required",
			"path", path)
		return true
	}

	token := getToken(app.Basic.Field, r)
	secret := []byte(app.Basic.Token)

	app.Log.Debug("checking basic auth",
		"path", path,
		"required", required,
		"exists", exists)

	return auth.Basic(secret, token)
}
