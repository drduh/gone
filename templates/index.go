package templates

import (
	"github.com/drduh/gone/settings"
	"github.com/drduh/gone/storage"
)

// Index represents index HTML page elements.
type Index struct {

	// Authentication configuration
	settings.Auth

	// Content sharing default limits
	settings.Default

	// Error messages
	settings.Error

	// Index page HTML properties
	settings.Index

	// Content limits
	settings.Limit

	// Server paths
	settings.Paths

	// Content storage copy
	Storage storage.Snapshot

	// Server name
	Hostname string

	// Display build details in footer
	ShowBuild bool

	// Selected CSS theme
	Theme string

	// Random strings output
	RandomStrs []string

	// Random type form element
	RandomType string

	// Time since server start
	Uptime string

	// Application version/build information
	Version map[string]string

	// Wall content not saved
	WallDraft string

	// Wall changed before it could be saved or cleared
	WallStale bool
}
