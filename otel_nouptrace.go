//go:build nouptrace

package logger

// defaultOtelBackend is nil in a build with -tags nouptrace: InitOtel then
// uses only a registered backend, such as the one
// github.com/kubescape/go-logger/uptracesetup registers when imported.
var defaultOtelBackend *OtelBackend
