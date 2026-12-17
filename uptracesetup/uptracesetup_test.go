package uptracesetup_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	logger "github.com/kubescape/go-logger"
	_ "github.com/kubescape/go-logger/uptracesetup"
	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

// TestImportRegistersBackend checks that a blank import is enough for the
// root package's InitOtel to configure OpenTelemetry through uptrace, which is
// what existing callers of logger.InitOtel rely on.
func TestImportRegistersBackend(t *testing.T) {
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tracenoop.NewTracerProvider())
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	_, span := otel.Tracer("test").Start(context.Background(), "before")
	assert.False(t, span.IsRecording(), "spans recorded before InitOtel")
	span.End()

	ctx := logger.InitOtel("svc", "v1", "account", "cluster", url.URL{Host: "127.0.0.1:1"})
	shutdownCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	defer logger.ShutdownOtel(shutdownCtx)

	_, span = otel.Tracer("test").Start(ctx, "after")
	defer span.End()
	assert.True(t, span.IsRecording(), "logger.InitOtel did not configure the uptrace tracer provider")
	assert.True(t, span.SpanContext().IsValid())
}
