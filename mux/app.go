package mux

import (
	"context"
	"net/http"
	"sync"

	"github.com/alexpts/go-mux-http/mux/layer/resolver"
	"github.com/alexpts/go-mux-http/mux/layer/runner"
	"github.com/alexpts/go-mux-http/mux/layer/store"
)

type runnerCtxKey struct{}

type App struct {
	*store.LayersStore
	resolver   resolver.IResolver
	runnerPool *sync.Pool
}

func NewApp(layersStore *store.LayersStore, resolverDep resolver.IResolver) App {
	if layersStore == nil {
		layersStore = store.New(nil)
	}

	if resolverDep == nil {
		resolverDep = &resolver.RequestResolver{}
	}

	return App{
		LayersStore: layersStore,
		resolver:    resolverDep,
		runnerPool: &sync.Pool{
			// Layers are captured when runner is created; configure app before serving requests.
			New: func() any {
				return &runner.Runner{
					Resolver: resolverDep,
					Layers:   layersStore.GetLayers(),
				}
			},
		},
	}
}

// ServeHTTP - implement mux/http handler.
func (app *App) ServeHTTP(w http.ResponseWriter, inReq *http.Request) {
	// работаем со своей копией данных, чтобы не было гонок
	runnerCtx, req, isNew := app.getRunner(inReq)
	if isNew {
		defer app.releaseRunner(runnerCtx)
	}

	runnerCtx.ServeHTTP(w, req)
}

func (app *App) getRunner(req *http.Request) (*runner.Runner, *http.Request, bool) {
	ctx := req.Context()

	runnerCtx, _ := getMuxRunnerCtx(ctx)
	if runnerCtx != nil {
		return runnerCtx, req, false
	}

	runnerCtx = app.acquireRunner()
	ctx = context.WithValue(ctx, runnerCtxKey{}, runnerCtx)
	req = req.WithContext(ctx)

	return runnerCtx, req, true
}

func (app *App) acquireRunner() *runner.Runner {
	runnerCtx := app.runnerPool.Get().(*runner.Runner)
	return runnerCtx
}

func (app *App) releaseRunner(runnerCtx *runner.Runner) {
	runnerCtx.Reset()
	app.runnerPool.Put(runnerCtx)
}

func getMuxRunnerCtx(ctx context.Context) (*runner.Runner, bool) {
	runnerCtx, isSet := ctx.Value(runnerCtxKey{}).(*runner.Runner)
	return runnerCtx, isSet
}

// GetUriParam returns uri param by name for current request.
func GetUriParam(req *http.Request, name string) (string, bool) {
	if req == nil {
		return ``, false
	}

	runnerCtx, isSet := getMuxRunnerCtx(req.Context())
	if !isSet || runnerCtx == nil {
		return ``, false
	}

	value, isSet := runnerCtx.UriParams[name]
	return value, isSet
}

// GetUriParams returns copy of uri params for current request.
func GetUriParams(req *http.Request) map[string]string {
	if req == nil {
		return nil
	}

	runnerCtx, isSet := getMuxRunnerCtx(req.Context())
	if !isSet || runnerCtx == nil || len(runnerCtx.UriParams) == 0 {
		return nil
	}

	params := make(map[string]string, len(runnerCtx.UriParams))
	for k, v := range runnerCtx.UriParams {
		params[k] = v
	}

	return params
}

// Mount - mount layers from another application to current application.
func (app *App) Mount(app2 App, prefix string) *App {
	for _, l := range app2.GetLayers() {
		newLayer := l

		newLayer.Path = prefix + l.Path
		if l.Path == `` {
			newLayer.Path += `/.*`
		}

		app.AddLayer(newLayer)
	}

	return app
}
