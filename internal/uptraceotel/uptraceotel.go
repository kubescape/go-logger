// Package uptraceotel holds the uptrace OpenTelemetry setup behind
// logger.InitOtel. It does not import the root package, so both the root
// package (default build) and the uptracesetup package can register it.
package uptraceotel

import (
	"context"
	"net/url"

	"github.com/uptrace/uptrace-go/uptrace"
	"go.opentelemetry.io/otel/attribute"
)

// InitOtel configures OpenTelemetry to export data to collectorUrl using the
// uptrace distro. Missing URL parts default to scheme "http", user "t" and
// path "1", which is the DSN form uptrace expects.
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
