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
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// TestImportRegistersBackend checks that a blank import is enough for the
// root package's InitOtel to configure OpenTelemetry through uptrace, which is
// what existing callers of logger.InitOtel rely on.
func TestImportRegistersBackend(t *testing.T) {
	_, isSDK := otel.GetTracerProvider().(*sdktrace.TracerProvider)
	assert.False(t, isSDK, "tracer provider configured before InitOtel")

	ctx := logger.InitOtel("svc", "v1", "account", "cluster", url.URL{Host: "127.0.0.1:1"})

	_, isSDK = otel.GetTracerProvider().(*sdktrace.TracerProvider)
	assert.True(t, isSDK, "logger.InitOtel did not configure the uptrace tracer provider")

	shutdownCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	logger.ShutdownOtel(shutdownCtx)
}
