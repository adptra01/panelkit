package panelkit

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Readiness checks database connectivity and verifies that every migration
// registered by the host has run. It returns 503 with pending names otherwise.
func Readiness(expected []string) web.Handler {
	return func(r *web.Request) *web.Response {
		payload := map[string]any{"status": "ok"}
		if _, err := db.Exec(r, "SELECT 1"); err != nil {
			return web.JSON(map[string]any{"status": "unavailable", "error": "database"}).WithStatus(http.StatusServiceUnavailable)
		}

		ran, err := ranMigrations(r)
		if err != nil {
			return web.JSON(map[string]any{"status": "unavailable", "error": "migrations table"}).WithStatus(http.StatusServiceUnavailable)
		}

		var pending []string
		for _, name := range expected {
			if !ran[name] {
				pending = append(pending, name)
			}
		}
		if len(pending) > 0 {
			return web.JSON(map[string]any{"status": "unavailable", "pending": pending}).WithStatus(http.StatusServiceUnavailable)
		}

		payload["migrations"] = len(expected)
		return web.JSON(payload)
	}
}

func ranMigrations(ctx context.Context) (map[string]bool, error) {
	names, err := db.Select[string](ctx, "SELECT migration FROM migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	ran := make(map[string]bool, len(names))
	for _, name := range names {
		ran[name] = true
	}
	return ran, nil
}

// IsNotFound maps the framework's not-found sentinel.
func IsNotFound(err error) bool {
	return db.IsNotFound(err)
}
