//go:build !nouptrace

package logger_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	logger "github.com/kubescape/go-logger"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
)

// TestDefaultBuildInitOtelExportsSpans is the regression test for unchanged
// callers: in a default build, a program that uses only the root API
// (logger.InitOtel, a span, logger.ShutdownOtel) and imports nothing else from
// go-logger must still export its span to the collector on shutdown.
func TestDefaultBuildInitOtelExportsSpans(t *testing.T) {
	var mu sync.Mutex
	requests := map[string]int{}
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests[r.Method+" "+r.URL.Path]++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer collector.Close()

	previous := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	// Same call shape as the existing callers: only the collector host is set.
	ctx := logger.InitOtel("svc", "v1", "account", "cluster", url.URL{Host: collector.Listener.Addr().String()})
	_, span := otel.Tracer("test").Start(ctx, "unchanged-caller")
	span.End()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	logger.ShutdownOtel(shutdownCtx)

	mu.Lock()
	defer mu.Unlock()
	t.Logf("collector requests: %v", requests)
	assert.Equal(t, 1, requests["POST /v1/traces"], "span was not exported on ShutdownOtel")
}
