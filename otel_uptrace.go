//go:build !nouptrace

package logger

import "github.com/kubescape/go-logger/internal/uptraceotel"

// defaultOtelBackend is what InitOtel uses when no backend is registered: in a
// default build it is the uptrace setup, so InitOtel and ShutdownOtel keep
// their behaviour without any import. Only InitOtel reads it, so binaries that
// never call InitOtel do not link the uptrace setup code (as before this
// variable existed). Build with -tags nouptrace to leave uptrace and the OTel
// exporters out of the root package entirely.
var defaultOtelBackend = &OtelBackend{
	Init:     uptraceotel.InitOtel,
	Shutdown: uptraceotel.ShutdownOtel,
}
