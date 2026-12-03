// Command export writes the website to public/ so it can be hosted without Go.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/iclectic/golang-birmingham-website/internal/config"
	"github.com/iclectic/golang-birmingham-website/internal/content"
	"github.com/iclectic/golang-birmingham-website/internal/export"
	"github.com/iclectic/golang-birmingham-website/internal/server"
	"github.com/iclectic/golang-birmingham-website/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("export failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	out := flag.String("out", "public", "directory to write the static site into")
	flag.Parse()

	if os.Getenv("BASE_URL") == "" {
		if err := os.Setenv("BASE_URL", "https://golangbirmingham.com"); err != nil {
			return err
		}
	}
	if os.Getenv("ENVIRONMENT") == "" {
		if err := os.Setenv("ENVIRONMENT", "production"); err != nil {
			return err
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	c, err := content.Load(cfg.ContentDir)
	if err != nil {
		return err
	}
	handler, err := server.Handler(server.Options{
		Config:    cfg,
		Content:   c,
		Templates: web.Templates,
		Static:    web.Static,
	})
	if err != nil {
		return err
	}
	if err := export.Write(*out, handler, c, web.Static); err != nil {
		return err
	}
	fmt.Printf("wrote %s\n", *out)
	return nil
}
