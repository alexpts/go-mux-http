package resolver

import (
	"net/http"

	"github.com/alexpts/go-mux-http/internal"
	"github.com/alexpts/go-mux-http/mux/layer"
)

type RequestResolver struct{}

func (r *RequestResolver) ForRequest(
	l *layer.Layer,
	request *http.Request,
	checkMethod bool,
	params *map[string]string,
) *layer.Layer {
	if checkMethod && !isAllowMethod(l, request) {
		return nil
	}

	if l.Path == `` {
		return l
	}

	if l.ExactPath {
		if l.Path == request.URL.Path {
			return l
		}

		return nil
	}

	l, matched := matchRegexpLayer(l, request)
	if l == nil {
		return nil
	}

	fillRequestUriParams(params, matched, l)

	return l
}

func isAllowMethod(l *layer.Layer, req *http.Request) bool {
	if len(l.Methods) == 0 {
		return true
	}

	return internal.InSlice(l.Methods, req.Method)
}

// matchRegexpLayer compare request and Layer config.
func matchRegexpLayer(l *layer.Layer, req *http.Request) (*layer.Layer, []string) {
	matched := l.RegExp.FindStringSubmatch(req.URL.Path)
	if len(matched) == 0 {
		return nil, matched
	}

	return l, matched
}

// [mutable].
func fillRequestUriParams(params *map[string]string, matched []string, l *layer.Layer) {
	if params == nil {
		return
	}

	groups := l.RegExp.SubexpNames()
	for i, name := range groups {
		if name != `` {
			if *params == nil {
				*params = make(map[string]string, len(groups)-1)
			}

			(*params)[name] = matched[i]
		}
	}
}
