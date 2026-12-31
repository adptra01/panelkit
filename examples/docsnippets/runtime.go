package docsnippets

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"github.com/adptra01/panelkit"
)

// Snippet: #mulai (laravel.Options registration + custom prefix)

// ApplicationOptions embeds the quick-start package in the host options.
func ApplicationOptions() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			QuickstartPackage(),
		},
	}
}

// CustomPrefixPackage mirrors the hint for mounting under another prefix.
func CustomPrefixPackage() *panelkit.Package {
	return &panelkit.Package{Resources: QuickstartResources(), RoutePrefix: "/admin"}
}

// Snippet: #readiness (routes/api.go)

// HostMigrations is the neutral stand-in for the host migrations list.
var HostMigrations = []struct{ Name string }{
	{Name: "2026_01_01_000001_create_articles"},
	{Name: "2026_01_01_000002_create_products"},
}

// ReadyRoute mirrors the readiness registration example.
func ReadyRoute(route *routing.Router, cfg *config.Config) {
	names := make([]string, 0, len(HostMigrations))
	for _, m := range HostMigrations {
		names = append(names, m.Name)
	}
	route.Get("/v1/ready", panelkit.Readiness(names))
}

// Snippet: #codegen (bootstrap/app.go)

// CodegenEnabled reports whether the host environment allows codegen routes.
func CodegenEnabled(cfg *config.Config) bool {
	return panelkit.CodegenEnabled(cfg)
}

// Snippet: #referensi (Package, New, Prefix, MetaPath, DefaultRoutePrefix)

// PanelPaths exposes the stable default prefix and metadata path constants.
func PanelPaths() map[string]string {
	return map[string]string{
		"default_prefix": panelkit.DefaultRoutePrefix,
		"meta_path":      panelkit.MetaPath,
	}
}
