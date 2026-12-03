// Package export writes the rendered website to a directory of static files.
package export

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/iclectic/golang-birmingham-website/internal/content"
)

// Write renders the public pages and copies static assets into dir.
// dir is replaced. It must not be the filesystem root.
func Write(dir string, handler http.Handler, c *content.Content, static fs.FS) error {
	cleaned := filepath.Clean(dir)
	if cleaned == "." || cleaned == "/" || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return fmt.Errorf("refusing to export into %s", dir)
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	for _, page := range pages(c) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, page.url, nil))
		if rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
			return fmt.Errorf("%s: status %d", page.url, rec.Code)
		}
		if page.file == "404.html" && rec.Code != http.StatusNotFound {
			return fmt.Errorf("404 page returned status %d", rec.Code)
		}
		if page.file != "404.html" && rec.Code != http.StatusOK {
			return fmt.Errorf("%s: status %d", page.url, rec.Code)
		}
		dest := filepath.Join(dir, filepath.FromSlash(page.file))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, rec.Body.Bytes(), 0o644); err != nil {
			return err
		}
	}
	return copyStatic(dir, static)
}

type page struct {
	url  string
	file string
}

func pages(c *content.Content) []page {
	out := []page{
		{url: "/", file: "index.html"},
		{url: "/speaking", file: "speaking/index.html"},
		{url: "/sponsors", file: "sponsors/index.html"},
		{url: "/organisers", file: "organisers/index.html"},
		{url: "/code-of-conduct", file: "code-of-conduct/index.html"},
		{url: "/privacy", file: "privacy/index.html"},
		{url: "/robots.txt", file: "robots.txt"},
		{url: "/sitemap.xml", file: "sitemap.xml"},
		{url: "/this-page-does-not-exist", file: "404.html"},
	}
	for _, event := range c.Events {
		out = append(out,
			page{url: "/events/" + event.Slug, file: "events/" + event.Slug + "/index.html"},
			page{url: "/events/" + event.Slug + "/calendar.ics", file: "events/" + event.Slug + "/calendar.ics"},
		)
	}
	return out
}

func copyStatic(dir string, static fs.FS) error {
	return fs.WalkDir(static, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasSuffix(name, ".gitkeep") {
			return nil
		}
		data, err := fs.ReadFile(static, name)
		if err != nil {
			return err
		}
		dest := filepath.Join(dir, "static", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0o644)
	})
}
