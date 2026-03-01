package tmt88v

import (
	"bufio"
	"os"
)

// FileTransport implements Transport using a file descriptor (e.g., /dev/usb/lp0).
// It uses buffered writes for efficiency and supports bidirectional communication
// via the usblp kernel driver.
type FileTransport struct {
	f   *os.File
	buf *bufio.Writer
}

// Compile-time interface check
var _ Transport = (*FileTransport)(nil)

// OpenFile opens a file-based transport to the printer device.
// path is typically "/dev/usb/lp0" for USB-connected printers.
func OpenFile(path string, opts ...Option) (*FileTransport, error) {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	bufferSize := cfg.bufferSize
	if bufferSize <= 0 {
		bufferSize = defaultBufferSize
	}
	return &FileTransport{
		f:   f,
		buf: bufio.NewWriterSize(f, bufferSize),
	}, nil
}

// Write writes data to the buffered writer.
func (t *FileTransport) Write(p []byte) (int, error) {
	return t.buf.Write(p)
}

// Read reads data directly from the file (for status responses).
func (t *FileTransport) Read(p []byte) (int, error) {
	return t.f.Read(p)
}

// Flush flushes the write buffer to the device.
func (t *FileTransport) Flush() error {
	return t.buf.Flush()
}

// Close flushes and closes the file descriptor.
func (t *FileTransport) Close() error {
	if err := t.buf.Flush(); err != nil {
		_ = t.f.Close()
		return err
	}
	return t.f.Close()
}
