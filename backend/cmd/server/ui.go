package main

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/labstack/echo/v5"
)

// Serve only the Vite output directory. Missing API routes and assets must
// return 404 instead of the Vue entry page.
func registerUI(e *echo.Echo, dir string) error {
	files := os.DirFS(dir)
	if _, err := fs.Stat(files, "index.html"); err != nil {
		return err
	}
	serve := func(c *echo.Context) error {
		p := strings.TrimPrefix(c.Request().URL.Path, "/")
		if p == "api" || strings.HasPrefix(p, "api/") {
			return echo.ErrNotFound
		}
		if p == "" || (path.Ext(p) == "" && !strings.HasPrefix(p, "assets/")) {
			p = "index.html"
			c.Response().Header().Set("Cache-Control", "no-cache")
		}
		if !fs.ValidPath(p) {
			return echo.ErrNotFound
		}
		info, err := fs.Stat(files, p)
		if err != nil || !info.Mode().IsRegular() {
			return echo.ErrNotFound
		}
		http.ServeFileFS(c.Response(), c.Request(), files, p)
		return nil
	}
	e.GET("/*", serve)
	e.HEAD("/*", serve)
	return nil
}
