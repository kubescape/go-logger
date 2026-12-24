package iconlogger

import (
	"fmt"
	"os"
	"time"

	spinnerpkg "github.com/briandowns/spinner"
	"github.com/mattn/go-isatty"
)

func (il *IconLogger) StartSpinner(w *os.File, message string) {
	il.startSpinner(w, message)
}

// startSpinner reports whether a spinner is active. Without one the message is not
// shown, and the caller has to print it.
func (il *IconLogger) startSpinner(w *os.File, message string) bool {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner != nil && il.spinner.Active() {
		return true
	}
	if !isSupported() {
		return false
	}
	il.spinner = spinnerpkg.New(spinnerpkg.CharSets[70], 100*time.Millisecond, spinnerpkg.WithWriterFile(w)) // Build our new spinner
	il.spinner.Prefix = " "
	il.spinner.Suffix = " " + message
	il.spinner.Start()
	if !il.spinner.Active() {
		// The library does not start a spinner when w is not a terminal.
		il.spinner = nil
		return false
	}
	return true
}

func (il *IconLogger) StopSpinner(message string) {
	il.stopSpinner(message)
}

// stopSpinner ends the spinner, also a paused one, so that nothing resumes it later.
// It reports whether there was one. Without a spinner the message is not printed, and
// the caller has to print it.
func (il *IconLogger) stopSpinner(message string) bool {
	il.mutex.Lock()
	defer il.mutex.Unlock()

	if il.spinner == nil {
		return false
	}
	if il.spinner.Active() {
		il.spinner.FinalMSG = message
		il.spinner.Stop()
	} else {
		// Stop does nothing for a paused spinner.
		fmt.Fprint(il.writer, message)
	}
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
