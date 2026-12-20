package logger

import (
	"context"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/kubescape/go-logger/helpers"
	"github.com/kubescape/go-logger/iconlogger"
	"github.com/kubescape/go-logger/nonelogger"
	"github.com/kubescape/go-logger/prettylogger"
	"github.com/kubescape/go-logger/structuredlogger"
	"github.com/kubescape/go-logger/zaplogger"
)

const (
	// Logger level environment name
	EnvLoggerLevel = "KS_LOGGER_LEVEL"
	// Logger name environment name
	EnvLoggerName = "KS_LOGGER_NAME"
)

var (
	// loggerPtr stores *helpers.ILogger; accessed atomically for lock-free reads.
	loggerPtr atomic.Pointer[helpers.ILogger]
	// initMu serializes initialization in InitLogger and the lazy path of L().
	initMu sync.Mutex
)

// L returns the initialized logger. If no logger has been set, it lazily initializes the default.
func L() helpers.ILogger {
	if p := loggerPtr.Load(); p != nil {
		return *p
	}
	initMu.Lock()
	defer initMu.Unlock()
	if p := loggerPtr.Load(); p != nil {
		return *p
	}
	initLoggerInternal("")
	return *loggerPtr.Load()
}

/*
	InitLogger initialize desired logger

Use:
InitLogger("<logger name>")

Supported logger names (call ListLoggersNames() for listing supported loggers)
- "pretty", "colorful": Human friendly colorful logger
- "slog": Structured logger from package "log/slog" with OpenTelemetry support
- "zap": Logger from package "go.uber.org/zap"
- "none", "mock", "empty", "ignore": Logger will not print anything
- "icon", "emoji": Human friendly logger with colors and icons/symbols

Default:
- "pretty"

If the logger name is empty, will try to get the logger name from the environment variable KS_LOGGER_NAME.
If the logger level environment variable is set, will set the logger level to the value of the environment variable.

e.g.
InitLogger("none") -> will initialize the mock logger
*/
func InitLogger(loggerName string) {
	initMu.Lock()
	defer initMu.Unlock()
	initLoggerInternal(loggerName)
}

func initLoggerInternal(loggerName string) {
	if loggerName == "" {
		loggerName = os.Getenv(EnvLoggerName)
	}

	var newLogger helpers.ILogger
	switch strings.ToLower(loggerName) {
	case structuredlogger.LoggerName:
		newLogger = structuredlogger.NewStructuredLogger()
	case zaplogger.LoggerName:
		newLogger = zaplogger.NewZapLogger()
	case prettylogger.LoggerName, "colorful":
		newLogger = prettylogger.NewPrettyLogger()
	case iconlogger.LoggerName, "emoji":
		newLogger = iconlogger.NewIconLogger()
	case nonelogger.LoggerName, "mock", "empty", "ignore":
		newLogger = nonelogger.NewNoneLogger()
	default:
		newLogger = prettylogger.NewPrettyLogger()
	}

	if lev := os.Getenv(EnvLoggerLevel); lev != "" {
		if err := newLogger.SetLevel(lev); err != nil {
			newLogger.Warning("failed to set logger level", helpers.String("environment", EnvLoggerLevel), helpers.Error(err))
		}
	}

	// Caller must hold initMu.
	iface := helpers.ILogger(newLogger)
	loggerPtr.Store(&iface)
}

func InitDefaultLogger() {
	InitLogger("")
}

func DisableColor(flag bool) {
	prettylogger.DisableColor(flag)
}

func EnableColor(flag bool) {
	prettylogger.EnableColor(flag)
}

func ListLoggersNames() []string {
	return []string{prettylogger.LoggerName, structuredlogger.LoggerName, iconlogger.LoggerName, zaplogger.LoggerName, nonelogger.LoggerName}
}

// OtelBackend is an OpenTelemetry setup that InitOtel and ShutdownOtel
// delegate to.
//
// In a default build InitOtel falls back to the uptrace setup when no backend
// is registered, so InitOtel and ShutdownOtel behave as they always have.
// Building with -tags nouptrace leaves the uptrace distro, the OpenTelemetry
// SDK and the OTLP exporters out of the root package; such a build gets the
// uptrace setup only if it imports it explicitly:
//
//	import _ "github.com/kubescape/go-logger/uptracesetup"
type OtelBackend struct {
	Init     func(serviceName, version, accountId, clusterName string, collectorUrl url.URL) context.Context
	Shutdown func(ctx context.Context)
}

var (
	// otelBackend is the registered backend InitOtel uses.
	otelBackend atomic.Pointer[OtelBackend]
	// otelActive is the backend the last InitOtel call configured; ShutdownOtel
	// stops that one, even if another backend was registered since.
	otelActive atomic.Pointer[OtelBackend]
)

// RegisterOtelBackend sets the backend InitOtel and ShutdownOtel delegate to.
// A later call replaces an earlier one. Backends call it from their init.
func RegisterOtelBackend(backend OtelBackend) {
	otelBackend.Store(&backend)
}

// InitOtel configures OpenTelemetry to export data to OTEL_COLLECTOR_SVC
// through the registered OtelBackend or, when none is registered, the uptrace
// setup in a default build. It is required to call ShutdownOtel on the context at the end of the
// main.
//
// In a build with -tags nouptrace and no backend registered (no import of
// github.com/kubescape/go-logger/uptracesetup), InitOtel logs a warning,
// configures nothing and returns context.Background().
//
//	func main() {
//	  // configure otel
//	  ctx := logger.InitOtel("<service>", "<version>", "<account>", "<cluster>", url.URL{Host: os.Getenv("OTEL_COLLECTOR_SVC")})
//	  defer logger.ShutdownOtel(ctx)
//
//	  // create a span
//	  ctx, span := otel.Tracer("").Start(ctx, "<name of the span>")
//	  defer span.End()
//
//	  if err := cmd.Execute(ctx); err != nil {
//	      // attach log to the span
//	      logger.L().Ctx(ctx).Fatal(err.Error())
//	  }
//	}
func InitOtel(serviceName, version, accountId, clusterName string, collectorUrl url.URL) context.Context {
	backend := otelBackend.Load()
	if backend == nil {
		backend = defaultOtelBackend
	}
	if backend == nil || backend.Init == nil {
		L().Warning("logger.InitOtel: built with -tags nouptrace and no OpenTelemetry backend registered, telemetry is not configured; import _ \"github.com/kubescape/go-logger/uptracesetup\" in the main package")
		return context.Background()
	}
	otelActive.Store(backend)
	return backend.Init(serviceName, version, accountId, clusterName, collectorUrl)
}

// ShutdownOtel flushes and stops the backend that InitOtel configured, even if
// another backend was registered since. It does nothing when InitOtel did not
// configure a backend.
func ShutdownOtel(ctx context.Context) {
	if backend := otelActive.Swap(nil); backend != nil && backend.Shutdown != nil {
		backend.Shutdown(ctx)
	}
}
