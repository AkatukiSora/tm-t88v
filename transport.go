package tmt88v

import "io"

// Transport represents a connection to a printer.
// It provides bidirectional communication for sending ESC/POS commands
// and receiving status responses.
type Transport interface {
	io.ReadWriteCloser
	// Flush sends any buffered data to the printer.
	Flush() error
}
