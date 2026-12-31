package docsnippets

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/adptra01/panelkit"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Snippet: #impor (handler/import.go)

// ImportProducts mirrors the published CSV import handler. Note that
// ParseCSV keeps legacy header detection (only a leading "code"/"kode" cell
// is skipped); hosts uploading a header such as sku,nama,harga should use
// ParseProductRows below (ParseCSVWithOptions) as the site's own rules note.
func ImportProducts(r *web.Request) *web.Response {
	rows, err := panelkit.ParseCSV(r.FormValue("csv"))
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).
			WithStatus(http.StatusBadRequest)
	}

	inserted, failed, err := panelkit.ImportRows(r, rows,
		func(ctx context.Context, row []string) error {
			if len(row) < 3 {
				return errors.New("butuh 3 kolom: sku,nama,harga")
			}
			price, err := strconv.ParseInt(row[2], 10, 64)
			if err != nil {
				return fmt.Errorf("harga tidak valid")
			}
			product := Product{SKU: row[0], Name: row[1], PriceCents: price}
			return model.Create(ctx, &product)
		})
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).
			WithStatus(http.StatusInternalServerError)
	}
	return web.JSON(map[string]any{"inserted": inserted, "failed": failed})
}

// ParseProductRows uses the explicit header-aware parser documented under
// #impor for CSV files whose first row is sku,nama,harga.
func ParseProductRows(data string) ([][]string, error) {
	return panelkit.ParseCSVWithOptions(data, panelkit.ParseOptions{
		ExpectedColumns: []string{"sku", "nama", "harga"},
	})
}

// Snippet: #ekspor (handler/export.go)

// ExportProducts mirrors the published streaming export handler.
func ExportProducts(r *web.Request) *web.Response {
	rows := func(yield func([]string, error) bool) {
		products, err := model.Query[Product]().OrderBy("id").Get(r)
		if err != nil {
			yield(nil, err)
			return
		}
		for _, p := range products {
			row := []string{
				strconv.FormatInt(p.ID, 10),
				p.SKU,
				p.Name,
				strconv.FormatInt(p.PriceCents, 10),
			}
			if !yield(row, nil) {
				return
			}
		}
	}
	return panelkit.ExportCSV[[]string]("products.csv",
		[]string{"id", "sku", "name", "price_cents"}, rows)
}

// ExportProductRows is the same ExportCSV call fed from an in-memory slice,
// so the response can be exercised without a database in tests.
func ExportProductRows(products []Product) *web.Response {
	rows := func(yield func([]string, error) bool) {
		for _, p := range products {
			row := []string{
				strconv.FormatInt(p.ID, 10),
				p.SKU,
				p.Name,
				strconv.FormatInt(p.PriceCents, 10),
			}
			if !yield(row, nil) {
				return
			}
		}
	}
	return panelkit.ExportCSV[[]string]("products.csv",
		[]string{"id", "sku", "name", "price_cents"}, rows)
}
