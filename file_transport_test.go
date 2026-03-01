package tmt88v

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var _ Transport = (*FileTransport)(nil)

func TestFileTransportWriteFlush(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()

	ft := &FileTransport{f: w, buf: bufio.NewWriterSize(w, defaultBufferSize)}
	t.Cleanup(func() { _ = ft.Close() })

	want := []byte("ESC/POS test data")
	if _, err := ft.Write(want); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := ft.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	got := make([]byte, len(want))
	if _, err := io.ReadFull(r, got); err != nil {
		t.Fatalf("ReadFull: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFileTransportRead(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	ft := &FileTransport{f: r, buf: bufio.NewWriterSize(r, defaultBufferSize)}

	want := []byte{0x16}
	if _, err := w.Write(want); err != nil {
		t.Fatalf("pipe write: %v", err)
	}

	got := make([]byte, len(want))
	n, err := ft.Read(got)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if n != 1 || got[0] != want[0] {
		t.Fatalf("got %v (n=%d), want %v (n=1)", got[:n], n, want)
	}
}

func TestFileTransportCloseFlushes(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer r.Close()

	ft := &FileTransport{f: w, buf: bufio.NewWriterSize(w, defaultBufferSize)}

	want := []byte("close flushes buffer")
	if _, err := ft.Write(want); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := ft.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFileTransportOpenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "device.mock")

	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}

	ft, err := OpenFile(path, WithBufferSize(32))
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	t.Cleanup(func() { _ = ft.Close() })

	want := []byte("ping")
	if _, err := ft.Write(want); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if err := ft.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	if _, err := ft.f.Seek(0, io.SeekStart); err != nil {
		t.Fatalf("Seek: %v", err)
	}

	got := make([]byte, len(want))
	if _, err := io.ReadFull(ft, got); err != nil {
		t.Fatalf("ReadFull: %v", err)
	}
	if string(got) != string(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFileTransportWithBufferSize(t *testing.T) {
	cfg := defaultConfig()
	WithBufferSize(512)(cfg)
	if cfg.bufferSize != 512 {
		t.Fatalf("bufferSize: got %d, want 512", cfg.bufferSize)
	}

	cfg = defaultConfig()
	WithBufferSize(0)(cfg)
	if cfg.bufferSize != defaultBufferSize {
		t.Fatalf("bufferSize: got %d, want %d", cfg.bufferSize, defaultBufferSize)
	}
}
