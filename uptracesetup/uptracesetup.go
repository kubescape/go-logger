// Package uptracesetup configures OpenTelemetry with the uptrace distro and
// exports traces, metrics and logs to an OTLP collector.
//
// It lives outside the root package so that binaries which only log do not
// link the OpenTelemetry SDK and exporters. Importing it registers it as the
// backend of logger.InitOtel and logger.ShutdownOtel, so existing callers
// only need a blank import in their main package:
//
//	import _ "github.com/kubescape/go-logger/uptracesetup"
//
// New code can call InitOtel and ShutdownOtel from this package directly.
package uptracesetup

import (
	"context"
	"net/url"

	logger "github.com/kubescape/go-logger"
	"github.com/uptrace/uptrace-go/uptrace"
	"go.opentelemetry.io/otel/attribute"
)

func init() {
	logger.RegisterOtelBackend(logger.OtelBackend{
		Init:     InitOtel,
		Shutdown: ShutdownOtel,
	})
}

// InitOtel configures OpenTelemetry to export data to collectorUrl using the
// uptrace distro. Missing URL parts default to scheme "http", user "t" and
// path "1", which is the DSN form uptrace expects. It is required to call
// ShutdownOtel at the end of the main.
func InitOtel(serviceName, version, accountId, clusterName string, collectorUrl url.URL) context.Context {
	ctx := context.Background()
	if collectorUrl.Scheme == "" {
		collectorUrl.Scheme = "http"
	}
	if collectorUrl.User == nil {
		collectorUrl.User = url.User("t")
	}
	if collectorUrl.Path == "" {
		collectorUrl.Path = "1"
	}
	attrs := []attribute.KeyValue{
		attribute.String("account.id", accountId),
		attribute.String("cluster.name", clusterName),
	}

	uptrace.ConfigureOpentelemetry(
		uptrace.WithDSN(collectorUrl.String()),
		uptrace.WithServiceName(serviceName),
		uptrace.WithServiceVersion(version),
		uptrace.WithResourceAttributes(attrs...),
	)

	return ctx
}

// ShutdownOtel flushes and stops the providers InitOtel configured.
func ShutdownOtel(ctx context.Context) {
	_ = uptrace.Shutdown(ctx)
}
