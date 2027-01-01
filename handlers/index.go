package handlers

import (
	"net/http"
	"strings"

	"github.com/drduh/gone/config"
	"github.com/drduh/gone/templates"
)

const contentSecurityPolicy = `
	style-src       'self' 'unsafe-inline';
	form-action     'self';
	default-src     'none';
	base-uri        'none';
	child-src       'none';
	connect-src     'none';
	font-src        'none';
	frame-ancestors 'none';
	frame-src       'none';
	img-src         data:;
	manifest-src    'none';
	media-src       'none';
	object-src      'none';
	script-src      'none';
	worker-src      'none';
`

// Index handles requests to load and render the index page.
func Index(app *config.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := AuthRequest(w, r, app)
		if req == nil {
			return
		}

		app.Log.Info("serving index",
			"user", req)
		renderIndex(app, w, r, req, templates.Index{})
	}
}

// renderIndex completes page and executes the Index template.
func renderIndex(
	app *config.App,
	w http.ResponseWriter,
	r *http.Request,
	req *Request,
	page templates.Index) {
	if app.CSP {
		w.Header().Set("Content-Security-Policy",
			strings.Join(strings.Fields(contentSecurityPolicy), " "),
		)
	}

	theme := getDefaultTheme(app.Style.Theme)
	if app.Style.AllowPick {
		theme = getTheme(w, r, theme, app.Cookie.ID,
			app.Cookie.Time.GetDuration(),
			app.Style.Available)
	}

	response := templates.Index{
		Auth:       app.Auth,
		Default:    app.Default,
		Error:      app.Error,
		Hostname:   app.Hostname,
		Index:      app.Index,
		Limit:      app.Limit,
		Paths:      app.Paths,
		RandomStrs: page.RandomStrs,
		RandomType: page.RandomType,
		ShowBuild:  app.ShowBuild,
		Storage:    app.Snapshot(),
		Theme:      theme,
		Uptime:     app.Uptime(),
		Version:    app.Version,
		WallDraft:  page.WallDraft,
		WallStale:  page.WallStale,
	}

	if page.WallStale {
		w.WriteHeader(http.StatusConflict)
	}

	err := templates.IndexTemplate.Execute(w, response)
	if err != nil {
		app.Log.Error(app.TmplExec,
			"error", err.Error(),
			"user", req)
		writeJSON(w, http.StatusInternalServerError,
			errorJSON(app.TmplExec))
	}
}
