package uploads

import (
	"net/url"
	"path"
	"strings"

	"github.com/google/uuid"
)

// URL accepts bundled catalogue artwork, HTTP images, or an uploaded file ID.
func URL(directory, value string) string {
	if u, err := url.Parse(value); err == nil && u.Scheme == "" && u.Host == "" && strings.HasPrefix(u.Path, "/runtime/catalogue/") && path.Clean(u.Path) == u.Path && u.RawQuery == "" && u.Fragment == "" {
		return u.Path
	}
	if u, err := url.Parse(value); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		return value
	}
	if _, err := uuid.Parse(value); err != nil {
		return ""
	}
	return "/admin/media/" + url.PathEscape(directory) + "/" + value
}

// Image is the picture to show for a record: its upload when it has one, or
// else its bundled artwork.
func Image(directory, uploaded, artwork string) string {
	if u := URL(directory, uploaded); u != "" {
		return u
	}
	return URL(directory, artwork)
}
