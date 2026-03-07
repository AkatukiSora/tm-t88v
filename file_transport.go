package tmt88v

import (
	"bufio"
	"os"
	"strings"
	"syscall"
)

// FileTransport implements Transport using a file descriptor (e.g., /dev/usb/lp0).
// It uses buffered writes for efficiency and supports bidirectional communication
// via the usblp kernel driver.
type FileTransport struct {
	f          *os.File
	buf        *bufio.Writer
	fd         int
	useSyscall bool
}

// Compile-time interface check
var _ Transport = (*FileTransport)(nil)

// OpenFile opens a file-based transport to the printer device.
// path is typically "/dev/usb/lp0" for USB-connected printers.
func OpenFile(path string, opts ...Option) (*FileTransport, error) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	flags := cfg.fileOpenFlags
	if flags == 0 {
		if strings.HasPrefix(path, "/dev/usb/lp") {
			flags = os.O_WRONLY
		} else {
			flags = os.O_RDWR
		}
	}
	f, err := os.OpenFile(path, flags, 0)
	if err != nil {
		return nil, err
	}
	bufferSize := cfg.bufferSize
	if bufferSize <= 0 {
		bufferSize = defaultBufferSize
	}
	useSyscall := true
	if cfg.fileSyscallWrite >= 0 {
		useSyscall = cfg.fileSyscallWrite == 1
	}
	var buf *bufio.Writer
	if !useSyscall {
		buf = bufio.NewWriterSize(f, bufferSize)
	}
	return &FileTransport{
		f:          f,
		buf:        buf,
		fd:         int(f.Fd()),
		useSyscall: useSyscall,
	}, nil
}

// Write writes data to the printer device.
func (t *FileTransport) Write(p []byte) (int, error) {
	if t.useSyscall {
		return syscall.Write(t.fd, p)
	}
	return t.buf.Write(p)
}

// Read reads data directly from the file (for status responses).
func (t *FileTransport) Read(p []byte) (int, error) {
	return t.f.Read(p)
}

// Flush flushes the write buffer to the device.
func (t *FileTransport) Flush() error {
	if t.buf == nil {
		return nil
	}
	return t.buf.Flush()
}

// Close flushes and closes the file descriptor.
func (t *FileTransport) Close() error {
	if t.buf != nil {
		if err := t.buf.Flush(); err != nil {
			_ = t.f.Close()
			return err
		}
	}
	return t.f.Close()
}
