package mux

import (
	"testing"

	"github.com/alexpts/go-mux-http/mux/layer"
)

func TestRunnerCapturesLayersWhenCreated(t *testing.T) {
	app := NewApp(nil, nil)
	app.Get(`/before/`, layer.Layer{})

	runnerCtx := app.acquireRunner()
	defer app.releaseRunner(runnerCtx)

	if len(runnerCtx.Layers) != 1 {
		t.Fatalf("expected runner to capture 1 layer, got %d", len(runnerCtx.Layers))
	}

	app.Get(`/after/`, layer.Layer{})

	if len(runnerCtx.Layers) != 1 {
		t.Fatalf("expected created runner to keep captured layers, got %d", len(runnerCtx.Layers))
	}

	if len(app.GetLayers()) != 2 {
		t.Fatalf("expected app store to contain 2 layers, got %d", len(app.GetLayers()))
	}
}
