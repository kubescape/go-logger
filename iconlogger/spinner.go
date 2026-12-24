package iconlogger

import (
	"os"
	"time"

	spinnerpkg "github.com/briandowns/spinner"
	"github.com/mattn/go-isatty"
)

func (il *IconLogger) StartSpinner(w *os.File, message string) {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner != nil && il.spinner.Active() {
		return
	}
	if isSupported() {
		il.spinner = spinnerpkg.New(spinnerpkg.CharSets[70], 100*time.Millisecond, spinnerpkg.WithWriterFile(w)) // Build our new spinner
		il.spinner.Prefix = " "
		il.spinner.Suffix = " " + message
		il.spinner.Start()
	}
}

func (il *IconLogger) StopSpinner(message string) {
	il.stopSpinner(message)
}

// stopSpinner reports whether a spinner was active. Without one the message is not
// printed, and the caller has to print it.
func (il *IconLogger) stopSpinner(message string) bool {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner == nil || !il.spinner.Active() {
		return false
	}
	il.spinner.FinalMSG = message
	il.spinner.Stop()
	il.spinner = nil
	return true
}

func (il *IconLogger) PauseSpinner() {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner == nil || !il.spinner.Active() {
		return
	}

	il.spinner.Stop()
}

func (il *IconLogger) ResumeSpinner() {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner == nil || il.spinner.Active() {
		return
	}
	if !isSupported() {
		return
	}
	il.spinner.Start()
}

func isSupported() bool {
	return isatty.IsTerminal(os.Stdout.Fd())
}
