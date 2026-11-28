package ctcli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// ErrInterrupted is returned when the user aborted the run.
var ErrInterrupted = errors.New("abgebrochen (Strg+C)")

var (
	runMu  sync.Mutex
	runCtx = context.Background()
)

// InstallInterruptHandler makes the first Ctrl+C (or SIGTERM) cancel
// Context() and print notice to stderr. Long-running loops check Context()
// or Interrupted() and return normally, so deferred clean-up still runs on
// the main goroutine. After the first signal the default behaviour is
// restored: a second Ctrl+C terminates at once. The returned function
// removes the handler.
func InstallInterruptHandler(notice string) func() {
	ctx, cancel := context.WithCancel(context.Background())
	runMu.Lock()
	runCtx = ctx
	runMu.Unlock()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})

	go func() {
		select {
		case <-signals:
			signal.Stop(signals)
			if notice != "" {
				fmt.Fprintln(os.Stderr, "\n"+notice)
			}
			cancel()
		case <-done:
		}
	}()

	return func() {
		close(done)
		signal.Stop(signals)
		cancel()
		runMu.Lock()
		runCtx = context.Background()
		runMu.Unlock()
	}
}

// Context is cancelled after the first Ctrl+C.
func Context() context.Context {
	runMu.Lock()
	defer runMu.Unlock()
	return runCtx
}

// Interrupted returns ErrInterrupted once the user has aborted the run.
func Interrupted() error {
	if Context().Err() != nil {
		return ErrInterrupted
	}
	return nil
}
