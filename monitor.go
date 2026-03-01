package tmt88v

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/AkatukiSora/tm-t88v/escpos"
)

const (
	defaultMonitorPollInterval = 500 * time.Millisecond
	defaultMonitorRetryDelay   = 20 * time.Millisecond
	defaultMonitorASBMask      = 0x0F
)

var (
	ErrMonitorAlreadyStarted = errors.New("status monitor already started")
	errMonitorNilTransport   = errors.New("status monitor transport is nil")
)

type MonitorMode int

const (
	MonitorModeASB MonitorMode = iota
	MonitorModePoll
)

type MonitorOption func(*monitorConfig)

type monitorConfig struct {
	mode          MonitorMode
	pollInterval  time.Duration
	asbMask       byte
	retryDelay    time.Duration
	readFn        func(context.Context, []byte) (int, error)
	writeFn       func([]byte) (int, error)
	flushFn       func() error
	tickerFactory func(time.Duration) monitorTicker
}

func defaultMonitorConfig(t Transport) monitorConfig {
	if t == nil {
		return monitorConfig{
			mode:         MonitorModeASB,
			pollInterval: defaultMonitorPollInterval,
			asbMask:      defaultMonitorASBMask,
			retryDelay:   defaultMonitorRetryDelay,
			readFn: func(context.Context, []byte) (int, error) {
				return 0, errMonitorNilTransport
			},
			writeFn: func([]byte) (int, error) {
				return 0, errMonitorNilTransport
			},
			flushFn: func() error {
				return errMonitorNilTransport
			},
			tickerFactory: defaultMonitorTicker,
		}
	}

	return monitorConfig{
		mode:         MonitorModeASB,
		pollInterval: defaultMonitorPollInterval,
		asbMask:      defaultMonitorASBMask,
		retryDelay:   defaultMonitorRetryDelay,
		readFn: func(_ context.Context, p []byte) (int, error) {
			return t.Read(p)
		},
		writeFn:       t.Write,
		flushFn:       t.Flush,
		tickerFactory: defaultMonitorTicker,
	}
}

type monitorTicker interface {
	Chan() <-chan time.Time
	Stop()
}

type defaultTicker struct {
	t *time.Ticker
}

func (d *defaultTicker) Chan() <-chan time.Time {
	return d.t.C
}

func (d *defaultTicker) Stop() {
	d.t.Stop()
}

func defaultMonitorTicker(interval time.Duration) monitorTicker {
	return &defaultTicker{t: time.NewTicker(interval)}
}

func WithMonitorMode(mode MonitorMode) MonitorOption {
	return func(cfg *monitorConfig) {
		cfg.mode = mode
	}
}

func WithMonitorPollInterval(interval time.Duration) MonitorOption {
	return func(cfg *monitorConfig) {
		if interval > 0 {
			cfg.pollInterval = interval
		}
	}
}

func WithMonitorASBMask(mask byte) MonitorOption {
	return func(cfg *monitorConfig) {
		cfg.asbMask = mask
	}
}

func withMonitorReadFunc(fn func(context.Context, []byte) (int, error)) MonitorOption {
	return func(cfg *monitorConfig) {
		if fn != nil {
			cfg.readFn = fn
		}
	}
}

func withMonitorTickerFactory(fn func(time.Duration) monitorTicker) MonitorOption {
	return func(cfg *monitorConfig) {
		if fn != nil {
			cfg.tickerFactory = fn
		}
	}
}

func withMonitorRetryDelay(delay time.Duration) MonitorOption {
	return func(cfg *monitorConfig) {
		if delay > 0 {
			cfg.retryDelay = delay
		}
	}
}

type StatusMonitor struct {
	transport Transport
	callback  func(Status)

	mode         MonitorMode
	pollInterval time.Duration
	asbMask      byte
	retryDelay   time.Duration

	readFn      func(context.Context, []byte) (int, error)
	writeFn     func([]byte) (int, error)
	flushFn     func() error
	newTickerFn func(time.Duration) monitorTicker

	mu      sync.RWMutex
	started bool
	cancel  context.CancelFunc
	done    chan struct{}
	last    Status
	hasLast bool
}

func NewStatusMonitor(t Transport, callback func(Status), opts ...MonitorOption) *StatusMonitor {
	cfg := defaultMonitorConfig(t)
	for _, opt := range opts {
		opt(&cfg)
	}

	return &StatusMonitor{
		transport:    t,
		callback:     callback,
		mode:         cfg.mode,
		pollInterval: cfg.pollInterval,
		asbMask:      cfg.asbMask,
		retryDelay:   cfg.retryDelay,
		readFn:       cfg.readFn,
		writeFn:      cfg.writeFn,
		flushFn:      cfg.flushFn,
		newTickerFn:  cfg.tickerFactory,
	}
}

func (m *StatusMonitor) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return ErrMonitorAlreadyStarted
	}

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	m.started = true
	m.cancel = cancel
	m.done = done
	m.mu.Unlock()

	go m.run(runCtx, done)
	return nil
}

func (m *StatusMonitor) run(ctx context.Context, done chan struct{}) {
	defer close(done)
	defer m.markStopped()

	switch m.mode {
	case MonitorModePoll:
		m.runPoll(ctx)
	default:
		m.runASB(ctx)
	}
}

func (m *StatusMonitor) markStopped() {
	m.mu.Lock()
	m.started = false
	m.cancel = nil
	m.done = nil
	m.mu.Unlock()
}

func (m *StatusMonitor) Stop() {
	m.mu.RLock()
	cancel := m.cancel
	done := m.done
	m.mu.RUnlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (m *StatusMonitor) LastStatus() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.last
}

func (m *StatusMonitor) runASB(ctx context.Context) {
	if err := m.sendCommand(escpos.EnableASB(m.asbMask).Bytes()); err != nil {
		return
	}

	for {
		if ctx.Err() != nil {
			return
		}

		status, err := m.readASBStatus(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return
			}
			m.sleepWithContext(ctx, m.retryDelay)
			continue
		}

		if ctx.Err() != nil {
			return
		}
		m.dispatchIfChanged(status)
	}
}

func (m *StatusMonitor) runPoll(ctx context.Context) {
	ticker := m.newTickerFn(m.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.Chan():
			status, err := m.pollStatus(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					return
				}
				continue
			}

			if ctx.Err() != nil {
				return
			}
			m.dispatchIfChanged(status)
		}
	}
}

func (m *StatusMonitor) readASBStatus(ctx context.Context) (Status, error) {
	buf := make([]byte, 4)
	if err := m.readExact(ctx, buf); err != nil {
		return Status{}, err
	}

	return assembleStatus(buf[0], buf[1], buf[2], buf[3]), nil
}

func (m *StatusMonitor) pollStatus(ctx context.Context) (Status, error) {
	b1, err := m.requestStatusByte(ctx, 1)
	if err != nil {
		return Status{}, err
	}
	b2, err := m.requestStatusByte(ctx, 2)
	if err != nil {
		return Status{}, err
	}
	b3, err := m.requestStatusByte(ctx, 3)
	if err != nil {
		return Status{}, err
	}
	b4, err := m.requestStatusByte(ctx, 4)
	if err != nil {
		return Status{}, err
	}

	return assembleStatus(b1, b2, b3, b4), nil
}

func (m *StatusMonitor) requestStatusByte(ctx context.Context, n byte) (byte, error) {
	if err := m.sendCommand(escpos.RealtimeStatus(n).Bytes()); err != nil {
		return 0, err
	}

	var out [1]byte
	if err := m.readExact(ctx, out[:]); err != nil {
		return 0, err
	}
	return out[0], nil
}

func (m *StatusMonitor) sendCommand(data []byte) error {
	if len(data) == 0 {
		return nil
	}

	for len(data) > 0 {
		n, err := m.writeFn(data)
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}

	if m.flushFn != nil {
		return m.flushFn()
	}
	return nil
}

func (m *StatusMonitor) readExact(ctx context.Context, p []byte) error {
	offset := 0
	for offset < len(p) {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		n, err := m.readFn(ctx, p[offset:])
		if n > 0 {
			offset += n
		}
		if err != nil {
			if errors.Is(err, io.EOF) && offset == len(p) {
				return nil
			}
			return err
		}
		if n == 0 {
			m.sleepWithContext(ctx, m.retryDelay)
		}
	}

	return nil
}

func (m *StatusMonitor) sleepWithContext(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}

	t := time.NewTimer(d)
	defer t.Stop()

	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

func (m *StatusMonitor) dispatchIfChanged(status Status) {
	m.mu.Lock()
	if m.hasLast && m.last == status {
		m.mu.Unlock()
		return
	}
	m.last = status
	m.hasLast = true
	cb := m.callback
	m.mu.Unlock()

	if cb != nil {
		cb(status)
	}
}

func assembleStatus(printer, offline, errb, paper byte) Status {
	p := ParsePrinterStatus(printer)
	o := ParseOfflineStatus(offline)
	e := ParseErrorStatus(errb)
	pa := ParsePaperStatus(paper)

	return Status{
		Online:               p.Online,
		DrawerOpen:           p.DrawerOpen,
		CoverOpen:            o.CoverOpen,
		PaperFeedButton:      o.PaperFeedButton,
		WaitingForOnline:     o.WaitingForOnline,
		RecoverableError:     e.RecoverableError,
		AutocutterError:      e.AutocutterError,
		UnrecoverableError:   e.UnrecoverableError,
		AutoRecoverableError: e.AutoRecoverableError,
		PaperNearEnd:         pa.PaperNearEnd,
		PaperEnd:             pa.PaperEnd,
	}
}
