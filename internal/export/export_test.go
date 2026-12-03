package export

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iclectic/golang-birmingham-website/internal/config"
	"github.com/iclectic/golang-birmingham-website/internal/content"
	"github.com/iclectic/golang-birmingham-website/internal/server"
	"github.com/iclectic/golang-birmingham-website/web"
)

func TestWrite(t *testing.T) {
	c, err := content.Load(filepath.Join("..", "..", "content"))
	if err != nil {
		t.Fatal(err)
	}
	handler, err := server.Handler(server.Options{
		Config:    &config.Config{Port: "0", BaseURL: "https://golangbirmingham.com", ContentDir: "content", Environment: "production"},
		Content:   c,
		Templates: web.Templates,
		Static:    web.Static,
		Now:       func() time.Time { return time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	if err := Write(dir, handler, c, web.Static); err != nil {
		t.Fatal(err)
	}

	home, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"£0", "to attend, always", "contact@golangbirmingham.com", "Bluetel Solutions", "/static/css/style.css"} {
		if !strings.Contains(string(home), want) {
			t.Errorf("index.html missing %q", want)
		}
	}
	for _, name := range []string{
		"speaking/index.html",
		"sponsors/index.html",
		"organisers/index.html",
		"code-of-conduct/index.html",
		"privacy/index.html",
		"404.html",
		"robots.txt",
		"sitemap.xml",
		"events/go-microservices-workshop/index.html",
		"events/go-microservices-workshop/calendar.ics",
		"static/css/style.css",
		"static/images/sponsors/bluetel.png",
		"static/images/team/ibim-braide.png",
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	ics, err := os.ReadFile(filepath.Join(dir, "events", "go-microservices-workshop", "calendar.ics"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ics), "BEGIN:VCALENDAR") {
		t.Error("calendar file is not an iCalendar document")
	}
	if _, err := os.Stat(filepath.Join(dir, "static", "images", "speakers", ".gitkeep")); !os.IsNotExist(err) {
		t.Error(".gitkeep was copied into the static site")
	}
}

func TestPublishedSite(t *testing.T) {
	home, err := os.ReadFile(filepath.Join("..", "..", "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"£0", "contact@golangbirmingham.com", "https://www.bluetel.co.uk/", "https://golangbirmingham.com"} {
		if !strings.Contains(string(home), want) {
			t.Errorf("published public/index.html missing %q", want)
		}
	}
}
