package iconlogger

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kubescape/go-logger/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Without a terminal on stdout there is no spinner, for example in a CI job or when the
// output goes to a pipe. The messages must still reach the writer.
func TestStartAndStopMessagesWithoutSpinner(t *testing.T) {
	// go test has no terminal on stdout, except when a compiled test runs by hand.
	if isSupported() {
		stdout := os.Stdout
		devNull, err := os.Open(os.DevNull)
		require.NoError(t, err)
		os.Stdout = devNull
		t.Cleanup(func() { os.Stdout = stdout; _ = devNull.Close() })
	}

	for level, want := range map[string]string{
		"info": getSymbol("info") + "Loading exceptions...\n" +
			getSymbol("error") + "Failed to load exceptions. error: not found\n" +
			getSymbol("success") + "Loaded policies\n",
		"error": getSymbol("error") + "Failed to load exceptions. error: not found\n",
		"fatal": "",
	} {
		t.Run(level, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "log")
			file, err := os.Create(path)
			require.NoError(t, err)
			defer file.Close()

			logger := NewIconLogger()
			logger.SetWriter(file)
			require.NoError(t, logger.SetLevel(level))
			logger.Start("Loading exceptions...")
			logger.StopError("Failed to load exceptions", helpers.Error(errors.New("not found")))
			logger.StopSuccess("Loaded policies")

			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, want, string(got))
		})
	}
}
