package docsnippets

import (
	"net/http"

	"github.com/adptra01/panelkit"
	"go.laravel.com/web"
)

// Snippet: #kursor (manual cursor encode/decode + response type)

// CursorExample encodes lastID, decodes it again and maps decode failures to
// the documented 400 JSON envelope. The site handler returns only the
// response; this helper also returns the cursor and id so tests can assert
// round-trip behaviour.
func CursorExample(lastID int64) (string, int64, *web.Response) {
	cursor := panelkit.EncodeCursor(lastID) // "djE6Mg" when lastID == 2

	id, err := panelkit.DecodeCursor(cursor)
	if err != nil {
		return cursor, 0, web.JSON(map[string]string{"error": "invalid cursor"}).
			WithStatus(http.StatusBadRequest)
	}
	return cursor, id, nil
}

// CursorResponse mirrors the CursorPage generic shown in the docs.
func CursorResponse(articles []Article, next string, perPage int, hasMore bool) panelkit.CursorPage[Article] {
	return panelkit.CursorPage[Article]{
		Data:       articles,
		NextCursor: next,
		PerPage:    perPage,
		HasMore:    hasMore,
	}
}

// Snippet: #fitur-v020 (query parameters: sort, direction, filter[field][op])
// Snippet: #error-envelope (400 envelope for rejected query parameters)

// ArticleListQuery parses the list query parameters against res using the
// same ParseListQuery call the list handler uses.
func ArticleListQuery(r *web.Request, res *panelkit.Resource) (panelkit.ListQuery, *web.Response) {
	q, err := panelkit.ParseListQuery(r.URL.Query(), res)
	if err != nil {
		// The real handler uses the shared clientErrorResponse envelope with
		// equal message/error keys and status 400.
		return panelkit.ListQuery{}, web.JSON(map[string]string{
			"message": err.Error(),
			"error":   err.Error(),
		}).WithStatus(http.StatusBadRequest)
	}
	return q, nil
}
