package panelkit

import (
	"net/http"

	"go.laravel.com/web"
)

// MetaPath is the stable metadata endpoint segment under the package prefix.
const MetaPath = "/meta"

func (p *Package) panelSchemaFor(resources []*Resource) PanelSchema {
	prefix := p.Prefix()
	schema := PanelSchema{
		Name:       "Panelkit",
		Prefix:     prefix,
		Resources:  make([]ResourceSchema, 0, len(resources)),
		Navigation: buildNavigation(resources),
	}
	for _, resource := range resources {
		schema.Resources = append(schema.Resources, resource.schema(prefix))
	}
	return schema
}

// MetaIndex serves the full panel schema (navigation + every visible resource).
func (p *Package) MetaIndex(r *web.Request) *web.Response {
	visible := p.visibleResources(r)
	return web.JSON(p.panelSchemaFor(visible))
}

// MetaResource serves the schema of one resource.
func (p *Package) MetaResource(r *web.Request) *web.Response {
	name := r.PathValue("resource")
	for _, resource := range p.Resources {
		if resource.Name != name {
			continue
		}
		if err := resource.Authorize(r, "viewAny"); err != nil {
			return web.Abort(http.StatusForbidden)
		}
		return web.JSON(resource.schema(p.Prefix()))
	}
	return web.JSON(map[string]string{"error": "resource not found"}).WithStatus(http.StatusNotFound)
}

func (p *Package) visibleResources(r *web.Request) []*Resource {
	out := make([]*Resource, 0, len(p.Resources))
	for _, resource := range p.Resources {
		if err := resource.Authorize(r, "viewAny"); err != nil {
			continue
		}
		out = append(out, resource)
	}
	return out
}
