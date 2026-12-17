package logger

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitOtelWithoutBackendIsNoop(t *testing.T) {
	otelBackend.Store(nil)
	t.Cleanup(func() { otelBackend.Store(nil) })

	ctx := InitOtel("svc", "v1", "account", "cluster", url.URL{Host: "collector:4317"})
	assert.NotNil(t, ctx)
	ShutdownOtel(ctx) // must not panic
}

func TestInitOtelDelegatesToRegisteredBackend(t *testing.T) {
	otelBackend.Store(nil)
	t.Cleanup(func() { otelBackend.Store(nil) })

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
