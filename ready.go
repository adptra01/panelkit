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
	return readinessWith(expected,
		func(ctx context.Context) error {
			_, err := db.Exec(ctx, "SELECT 1")
			return err
		},
		ranMigrations,
	)
}

// readinessWith isolates the probe logic from the database so the status and
// payload branches can be tested without a live connection.
func readinessWith(expected []string, ping func(context.Context) error, ran func(context.Context) (map[string]bool, error)) web.Handler {
	return func(r *web.Request) *web.Response {
		if err := ping(r); err != nil {
			return web.JSON(map[string]any{"status": "unavailable", "error": "database"}).WithStatus(http.StatusServiceUnavailable)
		}

		applied, err := ran(r)
		if err != nil {
			return web.JSON(map[string]any{"status": "unavailable", "error": "migrations table"}).WithStatus(http.StatusServiceUnavailable)
		}

		var pending []string
		for _, name := range expected {
			if !applied[name] {
				pending = append(pending, name)
			}
		}
		if len(pending) > 0 {
			return web.JSON(map[string]any{"status": "unavailable", "pending": pending}).WithStatus(http.StatusServiceUnavailable)
		}

		return web.JSON(map[string]any{"status": "ok", "migrations": len(expected)})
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
