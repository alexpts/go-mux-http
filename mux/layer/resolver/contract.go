package resolver

import (
	"net/http"

	"github.com/alexpts/go-mux-http/mux/layer"
)

// IResolver resolves request layer and writes uri params into params.
type IResolver interface {
	ForRequest(
		*layer.Layer,
		*http.Request,
		bool,
		*map[string]string,
	) *layer.Layer
}
