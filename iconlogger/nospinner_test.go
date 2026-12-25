package iconlogger

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kubescape/go-logger/helpers"
	"github.com/mattn/go-isatty"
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

// useTerminal makes stdout a terminal for the test, so the logger supports a spinner.
func useTerminal(t *testing.T) *os.File {
	terminal, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil || !isatty.IsTerminal(terminal.Fd()) {
		t.Skip("no pseudo terminal")
	}
	stdout := os.Stdout
	os.Stdout = terminal
	t.Cleanup(func() { os.Stdout = stdout; _ = terminal.Close() })
	return terminal
}

// The operation is over, so its spinner must not start again, and the message must not be lost.
func TestStopMessageEndsPausedSpinner(t *testing.T) {
	for name, tt := range map[string]struct {
		stop func(*IconLogger)
		want string
	}{
		"success": {func(l *IconLogger) { l.StopSuccess("Done") }, getSymbol("success") + "Done\n"},
		"error":   {func(l *IconLogger) { l.StopError("Failed") }, getSymbol("error") + "Failed\n"},
	} {
		t.Run(name, func(t *testing.T) {
			terminal := useTerminal(t)
			path := filepath.Join(t.TempDir(), "log")
			file, err := os.Create(path)
			require.NoError(t, err)
			defer file.Close()

			logger := NewIconLogger()
			logger.SetWriter(terminal)
			logger.Start("Working")
			require.True(t, logger.spinner.Active())
			logger.PauseSpinner()
			logger.SetWriter(file)
			tt.stop(logger)
			logger.Info("Next")

			assert.False(t, logger.spinner != nil && logger.spinner.Active(), "the spinner started again")
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, tt.want+getSymbol("info")+"Next\n", string(got))
		})
	}
}

// With a terminal on stdout and stderr in a file, the library does not start the spinner.
func TestStartAndStopMessagesWithRedirectedWriter(t *testing.T) {
	useTerminal(t)
	path := filepath.Join(t.TempDir(), "log")
	file, err := os.Create(path)
	require.NoError(t, err)
	defer file.Close()

	logger := NewIconLogger()
	logger.SetWriter(file)
	logger.Start("Working")
	logger.StopSuccess("Done")

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, getSymbol("info")+"Working\n"+getSymbol("success")+"Done\n", string(got))
}
