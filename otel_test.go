package logger

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

// resetOtel clears the registered, active and default backends for one test
// and restores them afterwards, so the default build's uptrace fallback
// survives for other tests.
func resetOtel(t *testing.T) {
	backend, active, fallback := otelBackend.Load(), otelActive.Load(), defaultOtelBackend
	otelBackend.Store(nil)
	otelActive.Store(nil)
	defaultOtelBackend = nil
	t.Cleanup(func() {
		otelBackend.Store(backend)
		otelActive.Store(active)
		defaultOtelBackend = fallback
	})
}

func TestInitOtelWithoutBackendIsNoop(t *testing.T) {
	resetOtel(t)

	ctx := InitOtel("svc", "v1", "account", "cluster", url.URL{Host: "collector:4317"})
	assert.NotNil(t, ctx)
	ShutdownOtel(ctx) // must not panic
}

func TestInitOtelDelegatesToRegisteredBackend(t *testing.T) {
	resetOtel(t)

	type ctxKey struct{}
	var gotArgs []string
	var gotURL url.URL
	var shutdownCtx context.Context
	RegisterOtelBackend(OtelBackend{
		Init: func(serviceName, version, accountId, clusterName string, collectorUrl url.URL) context.Context {
			gotArgs = []string{serviceName, version, accountId, clusterName}
			gotURL = collectorUrl
			return context.WithValue(context.Background(), ctxKey{}, "backend")
		},
		Shutdown: func(ctx context.Context) { shutdownCtx = ctx },
	})

	ctx := InitOtel("svc", "v1", "account", "cluster", url.URL{Host: "collector:4317"})
	assert.Equal(t, []string{"svc", "v1", "account", "cluster"}, gotArgs)
	assert.Equal(t, url.URL{Host: "collector:4317"}, gotURL)
	assert.Equal(t, "backend", ctx.Value(ctxKey{}))

	ShutdownOtel(ctx)
	assert.Equal(t, ctx, shutdownCtx)
}

func TestShutdownOtelStopsTheBackendInitOtelUsed(t *testing.T) {
	resetOtel(t)

	var shutdowns []string
	backend := func(name string) OtelBackend {
		return OtelBackend{
			Init: func(string, string, string, string, url.URL) context.Context {
				return context.Background()
			},
			Shutdown: func(context.Context) { shutdowns = append(shutdowns, name) },
		}
	}

	RegisterOtelBackend(backend("first"))
	ctx := InitOtel("svc", "v1", "account", "cluster", url.URL{})
	RegisterOtelBackend(backend("second"))

	ShutdownOtel(ctx)
	ShutdownOtel(ctx) // a second call does nothing
	assert.Equal(t, []string{"first"}, shutdowns)
}

func TestShutdownOtelWithoutInitOtelIsNoop(t *testing.T) {
	resetOtel(t)

	called := false
	RegisterOtelBackend(OtelBackend{Shutdown: func(context.Context) { called = true }})
	ShutdownOtel(context.Background())
	assert.False(t, called)
}
