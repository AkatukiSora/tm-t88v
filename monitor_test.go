package tmt88v

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/AkatukiSora/tm-t88v/escpos"
)

type mockMonitorTransport struct {
	mu      sync.Mutex
	writes  [][]byte
	flushes int
}

func (m *mockMonitorTransport) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (m *mockMonitorTransport) Write(p []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := make([]byte, len(p))
	copy(b, p)
	m.writes = append(m.writes, b)
	return len(p), nil
}

func (m *mockMonitorTransport) Flush() error {
	m.mu.Lock()
	m.flushes++
	m.mu.Unlock()
	return nil
}

func (m *mockMonitorTransport) Close() error {
	return nil
}

func (m *mockMonitorTransport) Writes() [][]byte {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make([][]byte, len(m.writes))
	for i := range m.writes {
		c := make([]byte, len(m.writes[i]))
		copy(c, m.writes[i])
		out[i] = c
	}
	return out
}

type manualTicker struct {
	ch chan time.Time
}

func newManualTicker() *manualTicker {
	return &manualTicker{ch: make(chan time.Time, 16)}
}

func (m *manualTicker) Chan() <-chan time.Time {
	return m.ch
}

func (m *manualTicker) Stop() {}

func (m *manualTicker) Tick() {
	m.ch <- time.Now()
}

func channelReadFunc(ch <-chan byte) func(context.Context, []byte) (int, error) {
	return func(ctx context.Context, p []byte) (int, error) {
		if len(p) == 0 {
			return 0, nil
		}

		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case b, ok := <-ch:
			if !ok {
				return 0, io.EOF
			}
			p[0] = b
			return 1, nil
		}
	}
}

func enqueueStatus(ch chan<- byte, printer, offline, errb, paper byte) {
	ch <- printer
	ch <- offline
	ch <- errb
	ch <- paper
}

func readStatus(t *testing.T, ch <-chan Status) Status {
	t.Helper()
	select {
	case s := <-ch:
		return s
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for callback")
		return Status{}
	}
}

func assertNoStatus(t *testing.T, ch <-chan Status, d time.Duration) {
	t.Helper()
	select {
	case s := <-ch:
		t.Fatalf("unexpected callback: %#v", s)
	case <-time.After(d):
	}
}

func TestMonitorPollCallbackOnStatusChange(t *testing.T) {
	transport := &mockMonitorTransport{}
	readCh := make(chan byte, 32)
	ticker := newManualTicker()
	callbacks := make(chan Status, 8)

	m := NewStatusMonitor(
		transport,
		func(s Status) { callbacks <- s },
		WithMonitorMode(MonitorModePoll),
		WithMonitorPollInterval(time.Hour),
		withMonitorReadFunc(channelReadFunc(readCh)),
		withMonitorTickerFactory(func(time.Duration) monitorTicker { return ticker }),
	)

	if err := m.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(m.Stop)

	statusA := assembleStatus(0x16, 0x00, 0x00, 0x00)
	statusB := assembleStatus(0x1E, 0x04, 0x08, 0x60)

	enqueueStatus(readCh, 0x16, 0x00, 0x00, 0x00)
	ticker.Tick()
	if got := readStatus(t, callbacks); got != statusA {
		t.Fatalf("first callback mismatch: got %#v, want %#v", got, statusA)
	}

	enqueueStatus(readCh, 0x16, 0x00, 0x00, 0x00)
	ticker.Tick()
	assertNoStatus(t, callbacks, 80*time.Millisecond)

	enqueueStatus(readCh, 0x1E, 0x04, 0x08, 0x60)
	ticker.Tick()
	if got := readStatus(t, callbacks); got != statusB {
		t.Fatalf("second callback mismatch: got %#v, want %#v", got, statusB)
	}

	writes := transport.Writes()
	if len(writes) != 12 {
		t.Fatalf("writes: got %d, want 12", len(writes))
	}

	pattern := [][]byte{
		escpos.RealtimeStatus(1).Bytes(),
		escpos.RealtimeStatus(2).Bytes(),
		escpos.RealtimeStatus(3).Bytes(),
		escpos.RealtimeStatus(4).Bytes(),
	}

	for i, got := range writes {
		want := pattern[i%len(pattern)]
		if !bytes.Equal(got, want) {
			t.Fatalf("write[%d]: got %v, want %v", i, got, want)
		}
	}
}

func TestMonitorStopPreventsFurtherCallbacks(t *testing.T) {
	transport := &mockMonitorTransport{}
	readCh := make(chan byte, 16)
	callbacks := make(chan Status, 4)

	m := NewStatusMonitor(
		transport,
		func(s Status) { callbacks <- s },
		withMonitorReadFunc(channelReadFunc(readCh)),
	)

	if err := m.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}

	enqueueStatus(readCh, 0x16, 0x00, 0x00, 0x00)
	_ = readStatus(t, callbacks)

	m.Stop()

	enqueueStatus(readCh, 0x1E, 0x04, 0x08, 0x60)
	assertNoStatus(t, callbacks, 80*time.Millisecond)

	writes := transport.Writes()
	if len(writes) == 0 {
		t.Fatalf("expected ASB enable command write")
	}

	if !bytes.Equal(writes[0], escpos.EnableASB(defaultMonitorASBMask).Bytes()) {
		t.Fatalf("ASB enable command mismatch: got %v", writes[0])
	}
}

func TestMonitorLastStatusConcurrentAccess(t *testing.T) {
	transport := &mockMonitorTransport{}
	readCh := make(chan byte, 1024)

	m := NewStatusMonitor(
		transport,
		nil,
		withMonitorReadFunc(channelReadFunc(readCh)),
	)

	if err := m.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(m.Stop)

	stopReaders := make(chan struct{})
	var readers sync.WaitGroup
	for i := 0; i < 8; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stopReaders:
					return
				default:
					_ = m.LastStatus()
				}
			}
		}()
	}

	for i := 0; i < 200; i++ {
		if i%2 == 0 {
			enqueueStatus(readCh, 0x16, 0x00, 0x00, 0x00)
		} else {
			enqueueStatus(readCh, 0x1E, 0x04, 0x08, 0x60)
		}
	}

	want := assembleStatus(0x1E, 0x04, 0x08, 0x60)
	deadline := time.After(1 * time.Second)
	for {
		if got := m.LastStatus(); got == want {
			break
		}
		select {
		case <-deadline:
			t.Fatalf("last status never reached expected value")
		default:
			time.Sleep(2 * time.Millisecond)
		}
	}

	close(stopReaders)
	readers.Wait()

	if got := m.LastStatus(); got != want {
		t.Fatalf("LastStatus: got %#v, want %#v", got, want)
	}
}
