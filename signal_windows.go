//go:build windows

package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"twist/internal/log"
)

// setupSignalHandlers sets up Windows-compatible signal handlers
// Windows only supports SIGINT and SIGTERM reliably
func setupSignalHandlers() {
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-signalChan
		log.Error("SIGNAL RECEIVED", "signal", sig.String(), "stack", string(debug.Stack()))
		fmt.Fprintf(os.Stderr, "Application received signal %s. See twist_debug.log for details.\n", sig.String())
		os.Exit(1)
	}()
}
