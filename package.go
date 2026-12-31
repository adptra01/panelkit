// Package panelkit is a small, server-driven admin/CRUD runtime for
// Laravel Go applications.
//
// Applications declare resources with an immutable builder, validate them
// fail-fast at boot, and mount allowlisted CRUD handlers. The package owns
// generic mechanics (routing, allowlists, validation guards, CSV import and
// streaming export, readiness probes); every domain rule stays in the host
// application.
package panelkit

import (
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// DefaultRoutePrefix is used when Package.RoutePrefix is empty.
const DefaultRoutePrefix = "/panelkit"

// Package adapts a set of resources to the Laravel application lifecycle.
// RoutePrefix lets the host choose its own mount path (for example an admin
// namespace); the default is DefaultRoutePrefix.
type Package struct {
	Resources   []*Resource
	RoutePrefix string
}

// New creates a Package for the given resources.
func New(resources ...*Resource) *Package {
	return &Package{Resources: resources}
}

// Prefix returns the normalized route prefix.
func (p *Package) Prefix() string {
	prefix := strings.TrimRight(strings.TrimSpace(p.RoutePrefix), "/")
	if prefix == "" {
		return DefaultRoutePrefix
	}
	if !strings.HasPrefix(prefix, "/") {
		return "/" + prefix
	}
	return prefix
}

// Validate checks every resource declaration. It is fail-fast: the first
// problem is returned with the resource name and valid alternatives.
func (p *Package) Validate() error {
	seen := map[string]bool{}
	for _, resource := range p.Resources {
		if resource == nil {
			return fmt.Errorf("panelkit: nil resource registered")
		}
		if seen[resource.Name] {
			return fmt.Errorf("panelkit: duplicate resource %q", resource.Name)
		}
		seen[resource.Name] = true
		if err := resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// Register validates the package and mounts its routes. Returning an error
// prevents the host application from starting.
func (p *Package) Register(app *laravel.Registrar) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if app == nil {
		return nil
	}

	prefix := p.Prefix()
	app.Web(func(route *routing.Router, cfg *config.Config) {
		// Scaffolding helpers are local developer tools only. Production,
		// staging and test never register them, so the routes are simply 404.
		if CodegenEnabled(cfg) {
			codegen := route.Prefix(prefix)
			codegen.Get("/codegen", func(*web.Request) *web.Response {
				return web.JSON(map[string]string{"status": "available"})
			})
			codegen.Post("/codegen/{resource}", func(r *web.Request) *web.Response {
				return web.JSON(map[string]string{"resource": r.PathValue("resource"), "generated": "cli-only"})
			})
		}

		route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
			admin := route.Prefix(prefix)

			// Schema/metadata endpoints for schema-driven clients.
			admin.Get(MetaPath, p.MetaIndex)
			admin.Get(MetaPath+"/{resource}", p.MetaResource)

			for _, resource := range p.Resources {
				base := "/" + resource.Name
				admin.Get(base, resource.Handlers.Index)
				admin.Post(base, resource.Handlers.Create)
				admin.Get(base+"/{id}", resource.Handlers.Show)
				admin.Put(base+"/{id}", resource.Handlers.Update)
				admin.Patch(base+"/{id}", resource.Handlers.Update)
				admin.Delete(base+"/{id}", resource.Handlers.Destroy)

				// Typed row and bulk actions.
				if len(resource.rowHandlers) > 0 {
					admin.Post(base+"/{id}/actions/{action}", resource.DispatchRowAction)
				}
				if len(resource.bulkHandlers) > 0 {
					admin.Post(base+"/bulk/{action}", resource.DispatchBulkAction)
				}
			}
		})
	})

	return nil
}

// CodegenEnabled reports whether environment-gated generator routes may be
// registered. Only local/dev/demo runs qualify; test and production return
// false so the routes are absent (404), not merely protected.
func CodegenEnabled(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	switch strings.ToLower(string(cfg.App.Env)) {
	case "local", "dev", "demo":
		return true
	default:
		return false
	}
}
