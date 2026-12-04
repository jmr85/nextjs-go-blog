package config

import (
	"os"
	"strings"
)

const (
	defaultDBPath = "./data/blog.db"
	defaultSite   = "http://localhost:3000"
)

// DBPath returns the SQLite file path. Relative paths resolve from the
// process working directory, which is the project root under next dev/start.
func DBPath() string {
	if value := strings.TrimSpace(os.Getenv("BLOG_DB_PATH")); value != "" {
		return value
	}
	return defaultDBPath
}

// WriteToken protects POST/PATCH/DELETE when non-empty.
func WriteToken() string {
	return strings.TrimSpace(os.Getenv("BLOG_WRITE_TOKEN"))
}

// SiteURL is used for RSS links and absolute URLs.
func SiteURL() string {
	if value := strings.TrimSpace(os.Getenv("BLOG_SITE_URL")); value != "" {
		return strings.TrimRight(value, "/")
	}
	return defaultSite
}
