package layer

import (
	"regexp"
	"testing"
)

type recordingRegExpMaker struct {
	calls int
}

func (m *recordingRegExpMaker) MakeRegExp(Layer) *regexp.Regexp {
	m.calls++
	return regexp.MustCompile(`^dynamic$`)
}

func TestStdNormalizerSkipsRegExpForExactPath(t *testing.T) {
	maker := &recordingRegExpMaker{}
	normalizer := StdNormalizer{RegExpMaker: maker}

	normalized := normalizer.Normalize(Layer{Path: `/users/`})

	if !normalized.ExactPath {
		t.Fatal(`expected exact path`)
	}

	if normalized.RegExp != nil {
		t.Fatal(`expected no regexp for exact path`)
	}

	if maker.calls != 0 {
		t.Fatalf(`expected regexp maker not to be called, got %d calls`, maker.calls)
	}
}

func TestStdNormalizerBuildsRegExpForDynamicPath(t *testing.T) {
	maker := &recordingRegExpMaker{}
	normalizer := StdNormalizer{RegExpMaker: maker}

	normalized := normalizer.Normalize(Layer{Path: `/users/{id}/`})

	if normalized.ExactPath {
		t.Fatal(`expected dynamic path`)
	}

	if normalized.RegExp == nil {
		t.Fatal(`expected regexp for dynamic path`)
	}

	if maker.calls != 1 {
		t.Fatalf(`expected one regexp maker call, got %d`, maker.calls)
	}
}
