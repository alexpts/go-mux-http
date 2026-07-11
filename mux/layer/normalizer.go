package layer

import (
	"strconv"
	"strings"
)

type StdNormalizer struct {
	increment   int64
	RegExpMaker IRegExpMaker
}

// Normalize -.
func (n *StdNormalizer) Normalize(layer Layer) Layer {
	if layer.Name == `` {
		layer.Name = `l-` + strconv.FormatInt(n.increment, 10)
		n.increment++
	}

	if isExactPath(layer.Path) {
		layer.ExactPath = true
		return layer
	}

	layer.RegExp = n.RegExpMaker.MakeRegExp(layer)
	return layer
}

func isExactPath(path string) bool {
	if path == `` {
		return false
	}

	return !strings.ContainsAny(path, `\.+*?()|[]^${}`)
}
