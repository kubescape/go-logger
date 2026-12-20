// Package uptracesetup registers the uptrace OpenTelemetry setup as the
// backend of logger.InitOtel and logger.ShutdownOtel.
//
// A default build does not need it: the root package registers the same
// setup itself. It is the opt-in for builds with -tags nouptrace, which leave
// the uptrace distro, the OpenTelemetry SDK and the OTLP exporters out of the
// root package. Such a build imports it once in its main package to keep
// telemetry:
//
//	import _ "github.com/kubescape/go-logger/uptracesetup"
//
// InitOtel and ShutdownOtel can also be called from this package directly.
package uptracesetup

import (
	"context"
	"net/url"

	logger "github.com/kubescape/go-logger"
	"github.com/kubescape/go-logger/internal/uptraceotel"
)

func init() {
	logger.RegisterOtelBackend(logger.OtelBackend{
		Init:     uptraceotel.InitOtel,
		Shutdown: uptraceotel.ShutdownOtel,
	})
}

// InitOtel configures OpenTelemetry to export data to collectorUrl using the
// uptrace distro. Missing URL parts default to scheme "http", user "t" and
// path "1", which is the DSN form uptrace expects. It is required to call
// ShutdownOtel at the end of the main.
func InitOtel(serviceName, version, accountId, clusterName string, collectorUrl url.URL) context.Context {
	return uptraceotel.InitOtel(serviceName, version, accountId, clusterName, collectorUrl)
}

// ShutdownOtel flushes and stops the providers InitOtel configured.
func ShutdownOtel(ctx context.Context) {
	uptraceotel.ShutdownOtel(ctx)
}
