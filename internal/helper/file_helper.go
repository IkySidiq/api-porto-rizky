package helper

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// IsValidMediaURL checks whether rawURL is either a local upload path under
// expectedUploadPrefix (e.g. "/uploads/profile/") or an http/https URL.
func IsValidMediaURL(rawURL, expectedUploadPrefix string) bool {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 500 {
		return false
	}
	if strings.HasPrefix(trimmed, expectedUploadPrefix) && len(trimmed) > len(expectedUploadPrefix) {
		return !strings.Contains(trimmed, "..")
	}
	u, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// RemoveUploadedFile deletes a locally uploaded file from disk when urlPath
// matches expectedPrefix (e.g. "/uploads/profile/"). Missing files are ignored.
func RemoveUploadedFile(urlPath, expectedPrefix string) {
	trimmed := strings.TrimSpace(urlPath)
	if !strings.HasPrefix(trimmed, expectedPrefix) || strings.Contains(trimmed, "..") {
		return
	}

	relPath := strings.TrimPrefix(trimmed, "/")
	cleanPath := filepath.Clean(relPath)
	expectedDir := filepath.Clean(strings.TrimPrefix(expectedPrefix, "/"))
	if !strings.HasPrefix(cleanPath, expectedDir+string(filepath.Separator)) {
		return
	}

	if err := os.Remove(cleanPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}
