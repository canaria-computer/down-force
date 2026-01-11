/*
Copyright © 2025 canaria-computer
*/
package utils

import (
	"io"
	"os"

	"github.com/charmbracelet/log"
)

// DebugWriter is a writer that only outputs when log level is debug or below.
// This can be used for any debug output that should be controlled by the global log level.
type DebugWriter struct {
	Output io.Writer // The underlying writer (default: os.Stderr)
}

// NewDebugWriter creates a new DebugWriter that writes to os.Stderr
func NewDebugWriter() *DebugWriter {
	return &DebugWriter{Output: os.Stderr}
}

// NewDebugWriterWithOutput creates a new DebugWriter with a custom output writer
func NewDebugWriterWithOutput(output io.Writer) *DebugWriter {
	return &DebugWriter{Output: output}
}

// Write implements io.Writer interface.
// It only writes to the underlying writer when log level is debug or below.
func (w *DebugWriter) Write(p []byte) (n int, err error) {
	if log.GetLevel() <= log.DebugLevel {
		return w.Output.Write(p)
	}
	// Return length as if we wrote it, but don't actually write anything
	return len(p), nil
}
