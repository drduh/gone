// Package settings provides user-supplied and default
// application settings.
package settings

// Settings represents all application settings.
type Settings struct {

	// Auditor options
	Audit `json:"audit"`

	// Authentication requirements
	Auth `json:"auth"`

	// Errors to serve
	Error `json:"error"`

	// HTML index page options
	Index `json:"indexPage"`

	// Content sharing defaults
	Default `json:"default"`

	// Content limits
	Limit `json:"limit"`

	// Paths to route
	Paths `json:"paths"`

	// HTTP server timeout configuration
	Timeout `json:"timeouts"`

	// TLS configuration
	TLS `json:"tls"`

	// IP address to listen on ("127.0.0.1")
	ServerAddr string `json:"serverAddr,omitempty"`

	// TCP port to listen on (8080)
	ServerPort int `json:"serverPort,omitempty"`

	// Show build details in status response
	// and index footer
	ShowBuild bool `json:"showBuild,omitempty"`
}

// Audit represents auditor/log preferences.
type Audit struct {

	// Whether to log debug output
	LogDebug bool `json:"logDebug,omitempty"`

	// Optional file destination for log
	LogFilename string `json:"logFilename,omitempty"`

	// Format for datetime in log
	TimeFormat string `json:"timeFormat,omitempty"`
}

// Auth represents the authentication configuration.
type Auth struct {

	// Basic represents token-based authentication.
	Basic struct {

		// Header or form field name ("X-Auth")
		Field string `json:"field,omitempty"`

		// Authentication token string ("mySecret")
		Token string `json:"token,omitempty"`
	} `json:"basic"`

	// Require represents paths requiring authentication.
	Require struct {

		// HTML assets, such as stylesheet
		Assets bool `json:"assets,omitempty"`

		// Clear all Storage content
		Clear bool `json:"clear,omitempty"`

		// Download files
		Download bool `json:"download,omitempty"`

		// List files
		List bool `json:"list,omitempty"`

		// Read text messages
		Message bool `json:"msg,omitempty"`

		// Add text messages
		MessageAdd bool `json:"msgAdd,omitempty"`

		// Clear text messages
		MessageClear bool `json:"msgClear,omitempty"`

		// Delete a text message
		MessageDelete bool `json:"msgDelete,omitempty"`

		// Get text message with metadata
		MessageGet bool `json:"msgGet,omitempty"`

		// Get random output
		Random bool `json:"random,omitempty"`

		// Load root (index page)
		Root bool `json:"root,omitempty"`

		// Static content
		Static bool `json:"static,omitempty"`

		// Server status response
		Status bool `json:"status,omitempty"`

		// Upload files
		Upload bool `json:"upload,omitempty"`

		// User request information
		UserInfo bool `json:"userInfo,omitempty"`

		// Refresh user request mask
		UserRemask bool `json:"remask,omitempty"`

		// Read and write wall content
		Wall bool `json:"wall,omitempty"`
	} `json:"require"`

	// Duration to delay failed requests
	TarpitDelay Duration `json:"tarpitDelay"`
}

// Error represents responses error message strings.
type Error struct {

	// Failed to copy file
	Copy string `json:"copy,omitempty"`

	// Deny (not authorized)
	Deny string `json:"deny,omitempty"`

	// File exceeds size limit
	FileSize string `json:"fileSize,omitempty"`

	// Files exceed total size limit
	FileSizeAll string `json:"fileSizeAll,omitempty"`

	// Upload form not valid
	Form string `json:"form,omitempty"`

	// Message count exceeded configured limit
	MsgCount string `json:"msgCount,omitempty"`

	// Message empty or only whitespace
	MsgEmpty string `json:"msgEmpty,omitempty"`

	// Message length exceeded configured limit
	MsgLength string `json:"msgLength,omitempty"`

	// Message not found in Storage
	MsgNotFound string `json:"msgNotFound,omitempty"`

	// Filename not provided
	NoFilename string `json:"noFilename,omitempty"`

	// No files available
	NoFiles string `json:"noFiles,omitempty"`

	// Path not found
	NoPath string `json:"noPath,omitempty"`

	// File not found in Storage
	NotFound string `json:"notFound,omitempty"`

	// Too many requests
	RateLimit string `json:"rateLimit,omitempty"`

	// Template could not be executed
	TmplExec string `json:"tmplExec,omitempty"`

	// Template could not be parsed
	TmplParse string `json:"tmplParse,omitempty"`

	// Too many files selected for upload
	UploadCount string `json:"uploadCount,omitempty"`

	// Wall changed since the page was loaded
	WallChanged string `json:"wallChanged,omitempty"`

	// Too many characters in wall content
	WallLimit string `json:"wallLimit,omitempty"`
}

// Index represents index HTML page properties.
type Index struct {

	// Enable Content Security Policy (CSP)
	CSP bool `json:"csp,omitempty"`

	// Include link to VirusTotal (using File sum)
	LinkVT bool `json:"linkVT,omitempty"` //nolint:tagliatelle

	// Page title ("gone")
	Title string `json:"title,omitempty"`

	// Cookie represents cookie-based user preferences.
	Cookie struct {

		// Label ("goneTheme")
		ID string `json:"id,omitempty"`

		// Time cookie is valid for ("192h")
		Time Duration `json:"time"`
	} `json:"cookie"`

	// Style represents theme selection and options.
	Style struct {

		// Allow theme selection
		AllowPick bool `json:"allowPick,omitempty"`

		// List of available themes to choose from, if allowed
		Available []string `json:"available,omitempty"`

		// Theme to style with ("auto" for time-based option)
		Theme string `json:"theme,omitempty"`
	} `json:"style"`

	// Placeholder represents placeholder text in forms.
	Placeholder struct {

		// Authentication field
		Auth string `json:"auth,omitempty"`

		// File selection field
		File string `json:"file,omitempty"`

		// Message input field
		Message string `json:"message,omitempty"`
	} `json:"placeholder"`
}

// Default represents content sharing default options.
type Default struct {

	// Number of allowed downloads before File expiration
	Downloads int `json:"downloads,omitempty"`

	// Period of time before removing Files
	Expiration Duration `json:"duration"`
}

// Timeout represents HTTP server timeout durations.
type Timeout struct {

	// Time to keep idle keep-alive connections open ("90s")
	Idle Duration `json:"idle"`

	// Time to wait for a full request, including body ("20s")
	// Set to "0" to disable and rely on MaxBytesReader limits
	Read Duration `json:"read"`

	// Time to wait for request headers ("20s")
	ReadHeader Duration `json:"readHeader"`

	// Time to wait for a full response write ("20s")
	Write Duration `json:"write"`

	// Time to let inflight requests finish on stop ("10s")
	// Set to "0" to stop immediately
	Shutdown Duration `json:"shutdown"`
}

// Limit represents limits on content.
type Limit struct {

	// Requests per minute per client address to rate limit
	ReqsPerMinute int `json:"reqsPerMinute,omitempty"`

	// FileLimits represents file upload limits.
	FileLimits struct {

		// Frequency of file expiration check
		ExpiryCheck Duration `json:"expiryCheck"`

		// Maximum number of downloads until expiration
		MaxDownloads int `json:"maxDownloads,omitempty"`

		// Maximum number of selected files for upload
		MaxSelectFiles int `json:"maxSelectFiles,omitempty"`

		// Maximum duration until expiration
		MaxDuration Duration `json:"maxDuration"`

		// Extra characters allowed in file names
		NameExtraChars string `json:"nameExtraChars,omitempty"`

		// File name length
		NameLength int `json:"nameLength,omitempty"`

		// Maximum size for each individual file (in Megabytes)
		SizeEachMb int64 `json:"sizeEachMb,omitempty"`

		// Maximum total size for all files (in Megabytes)
		SizeTotalMb int64 `json:"sizeTotalMb,omitempty"`
	} `json:"fileLimits"`

	// MessageLimits represents message text limits.
	MessageLimits struct {

		// Maximum length of characters in a text message
		LengthChars int `json:"lengthChars,omitempty"`

		// Maximum count of text messages
		MaxCount int `json:"maxCount,omitempty"`
	} `json:"messageLimits"`

	// RandomLimits represents random string limits.
	RandomLimits struct {

		// Number of random strings to return
		StrCount int `json:"strCount,omitempty"`
	} `json:"randomLimits"`

	// WallLimits represents wall text limits.
	WallLimits struct {

		// Maximum length of characters in wall content
		LengthChars int `json:"lengthChars,omitempty"`
	} `json:"wallLimits"`
}

// Paths represents paths to handle.
type Paths struct {

	// HTML assets, such as stylesheet ("/assets/")
	Assets string `json:"assets,omitempty"`

	// Remove content ("/clear")
	Clear string `json:"clear,omitempty"`

	// File download ("/download/")
	Download string `json:"download,omitempty"`

	// File list ("/list")
	List string `json:"list,omitempty"`

	// Message read ("/msg")
	Message string `json:"msg,omitempty"`

	// Message add ("/msg/add")
	MessageAdd string `json:"msgAdd,omitempty"`

	// Message clear ("/msg/clear")
	MessageClear string `json:"msgClear,omitempty"`

	// Message delete ("/msg/delete/{count}")
	MessageDelete string `json:"msgDelete,omitempty"`

	// Message get by count ("/msg/{count}")
	MessageGet string `json:"msgGet,omitempty"`

	// Random output ("/random/")
	Random string `json:"random,omitempty"`

	// Default root path ("/")
	Root string `json:"root,omitempty"`

	// Embedded static file ("/static")
	Static string `json:"static,omitempty"`

	// Status check ("/status")
	Status string `json:"status,omitempty"`

	// File upload ("/upload")
	Upload string `json:"upload,omitempty"`

	// User request info ("/user/info")
	UserInfo string `json:"userInfo,omitempty"`

	// Refresh user request mask ("/user/remask")
	UserRemask string `json:"userRemask,omitempty"`

	// Editable text-area read and write ("/wall")
	WallModify string `json:"wallModify,omitempty"`
}

// TLS represents the HTTPS server configuration.
type TLS struct {

	// Path to PEM-encoded TLS certificate
	CertFile string `json:"fileCert,omitempty"`

	// Path to PEM-encoded TLS private key
	KeyFile string `json:"fileKey,omitempty"`
}
