package uploads

import (
	"net/url"

	"github.com/google/uuid"
)

// URL accepts seeded HTTP images or a file identifier produced by the uploader.
func URL(directory, value string) string {
	if u, err := url.Parse(value); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		return value
	}
	if _, err := uuid.Parse(value); err != nil {
		return ""
	}
	return "/admin/media/" + url.PathEscape(directory) + "/" + value
}
