package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/drduh/gone/config"
	"github.com/drduh/gone/storage"
	"github.com/drduh/gone/templates"
)

// Wall handles requests to read and modify Wall content.
func Wall(app *config.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := AuthRequest(w, r, app)
		if req == nil {
			return
		}

		if r.Method != http.MethodPost {
			content, meta := app.GetWall()
			app.Log.Info("serving wall",
				"length", meta.WallChars,
				"user", req)
			writeJSON(w, http.StatusOK, content)
			return
		}

		if r.PostFormValue(formFieldDownload) == formFieldWall {
			_, meta := app.GetWall()
			app.ServeWall(w)
			app.Log.Info("downloaded wall",
				"length", meta.WallChars,
				"user", req)
			return
		}

		formContent := strings.ReplaceAll(
			r.PostFormValue(formFieldWall), "\r\n", "\n")
		length := charCount(formContent)

		if length > app.WallLimits.LengthChars {
			writeJSON(w, http.StatusBadRequest,
				errorJSON(app.WallLimit))
			app.Log.Error(app.WallLimit,
				"excess", length-app.WallLimits.LengthChars,
				"length", length,
				"limit", app.WallLimits.LengthChars,
				"user", req)
			return
		}

		now := time.Now()
		base := r.PostFormValue(formFieldBase)
		meta, ok := app.SetWall(formContent, base, storage.WallMeta{
			WallModifiedTime:    now,
			WallModifiedTimeFmt: now.Format(app.TimeFormat),
			WallModifiedUser:    req.AddressMask,
		}, app.WallLimits.LengthChars)

		if !ok {
			app.Log.Error(app.WallChanged,
				"length", length,
				"user", req)
			refuseWall(app, w, r, req, formContent)
			return
		}

		if r.PostFormValue(formFieldClear) != "" {
			app.Log.Info("cleared wall",
				"user", req)
		}

		app.Log.Info("updated wall",
			"capacity", meta.WallCap,
			"length", length,
			"user", req)

		if wantsIndex(app, req) {
			toPath(w, r, app.Root)
			return
		}

		writeJSON(w, http.StatusOK, formContent)
	}
}

// refuseWall returns unsaved Wall content to the page it came from.
func refuseWall(app *config.App, w http.ResponseWriter,
	r *http.Request, req *Request, draft string) {
	if !wantsIndex(app, req) || app.Require.Root {
		writeJSON(w, http.StatusConflict,
			errorJSON(app.WallChanged))
		return
	}

	renderIndex(app, w, r, req, templates.Index{
		WallDraft: draft,
		WallStale: true,
	})
}
