package tests_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/alexpts/go-mux-http/mux"
	"github.com/alexpts/go-mux-http/mux/layer"
)

var (
	benchmarkBody       = []byte("ok")
	benchmarkStringSink string
)

type benchmarkResponseWriter struct {
	header http.Header
	status int
	bytes  int
}

func (w *benchmarkResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}

	return w.header
}

func (w *benchmarkResponseWriter) Write(data []byte) (int, error) {
	w.bytes += len(data)
	return len(data), nil
}

func (w *benchmarkResponseWriter) WriteHeader(statusCode int) {
	w.status = statusCode
}

func (w *benchmarkResponseWriter) Reset() {
	w.status = 0
	w.bytes = 0
}

func BenchmarkAppServeHTTP_CatchAll(b *testing.B) {
	app := createApp()
	app.Use(Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/api/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppServeHTTP_StaticPath(b *testing.B) {
	app := createApp()
	app.Get(`/users/`, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/users/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppServeHTTP_PathParam(b *testing.B) {
	app := createApp()
	app.Get(`/users/{id}/`, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		runnerCtx, _ := mux.GetMuxRunnerCtx(request.Context())
		benchmarkStringSink = runnerCtx.UriParams[`id`]
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/users/123/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppServeHTTP_Chain10(b *testing.B) {
	app := createApp()

	for i := 0; i < 9; i++ {
		app.Use(Layer{}, func(writer http.ResponseWriter, request *http.Request) {
			app.ServeHTTP(writer, request)
		})
	}

	app.Use(Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/api/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppServeHTTP_ManyLayersMatchLast(b *testing.B) {
	app := createApp()

	for i := 0; i < 100; i++ {
		path := `/route-` + strconv.Itoa(i) + `/`
		app.Get(path, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
			_, _ = writer.Write(benchmarkBody)
		})
	}

	app.Get(`/target/`, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/target/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppServeHTTP_ManyLayersMethodSkips(b *testing.B) {
	app := createApp()

	for i := 0; i < 100; i++ {
		app.Post(`/target/`, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
			_, _ = writer.Write(benchmarkBody)
		})
	}

	app.Get(`/target/`, Layer{}, func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	})

	req := createRequest(http.MethodGet, `/target/`)
	w := &benchmarkResponseWriter{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		w.Reset()
		app.ServeHTTP(w, req)
	}
}

func BenchmarkAppBuild_100StaticLayers(b *testing.B) {
	handler := func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		app := createApp()

		for routeID := 0; routeID < 100; routeID++ {
			app.Get(`/route-`+strconv.Itoa(routeID)+`/`, Layer{}, handler)
		}
	}
}

func BenchmarkAppBuild_100ParamLayers(b *testing.B) {
	handler := func(writer http.ResponseWriter, request *http.Request) {
		_, _ = writer.Write(benchmarkBody)
	}

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		app := createApp()

		for routeID := 0; routeID < 100; routeID++ {
			app.Get(
				`/users/{userID}/posts/{postID}/`+strconv.Itoa(routeID)+`/`,
				layer.Layer{
					Restrictions: layer.Restrictions{
						`userID`: `\d+`,
						`postID`: `\d+`,
					},
				},
				handler,
			)
		}
	}
}
