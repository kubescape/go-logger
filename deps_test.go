//go:build nouptrace

package logger

import (
	"os/exec"
	"strings"
	"testing"
)

// heavyOtelPrefixes are import paths the root package must not link in a
// build with -tags nouptrace: the uptrace distro and the OpenTelemetry SDK and
// exporters it pulls in. Such builds that want them import
// github.com/kubescape/go-logger/uptracesetup.
var heavyOtelPrefixes = []string{
	"github.com/uptrace/uptrace-go",
	"go.opentelemetry.io/otel/exporters/",
	"go.opentelemetry.io/otel/sdk",
	"google.golang.org/grpc",
}

// TestRootPackageDoesNotImportOtelExporters guards the import cone of the root
// package under -tags nouptrace: every package it imports is linked into every
// binary that uses go-logger, so the OTel exporter stack must stay out of it.
// The file only builds with the tag, and go list gets the same tag, so the
// subprocess checks the build configuration this test runs in.
func TestRootPackageDoesNotImportOtelExporters(t *testing.T) {
	out, err := exec.Command("go", "list", "-tags", "nouptrace", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -tags nouptrace -deps .: %v\n%s", err, out)
	}
	var found []string
	for _, pkg := range strings.Fields(string(out)) {
		for _, prefix := range heavyOtelPrefixes {
			if strings.HasPrefix(pkg, prefix) {
				found = append(found, pkg)
				break
			}
		}
	}
	if len(found) > 0 {
		t.Fatalf("with -tags nouptrace, root package github.com/kubescape/go-logger imports %d heavy OpenTelemetry packages:\n  %s",
			len(found), strings.Join(found, "\n  "))
	}
}
