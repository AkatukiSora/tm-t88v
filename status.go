package tmt88v

import "fmt"

// Status represents the current status of the printer.
// Fields are populated from DLE EOT status responses.
type Status struct {
	// Printer status (DLE EOT n=1)
	Online     bool // true if printer is online
	DrawerOpen bool // true if cash drawer is open (pin 3 high)

	// Offline status (DLE EOT n=2)
	CoverOpen        bool // true if printer cover is open
	PaperFeedButton  bool // true if paper feed button is pressed
	WaitingForOnline bool // true if waiting to go online

	// Error status (DLE EOT n=3)
	RecoverableError     bool // true if recoverable error occurred
	AutocutterError      bool // true if autocutter error occurred
	UnrecoverableError   bool // true if unrecoverable error occurred
	AutoRecoverableError bool // true if auto-recoverable error occurred

	// Paper sensor status (DLE EOT n=4)
	PaperNearEnd bool // true if paper is near end
	PaperEnd     bool // true if paper is out
}

// ParsePrinterStatus parses the DLE EOT n=1 response byte.
// Bit layout per ESC/POS spec:
//
//	bit 2: drawer kick-out connector pin 3 (1=high)
//	bit 3: online (0=online, 1=offline)
func ParsePrinterStatus(b byte) Status {
	return Status{
		Online:     (b>>3)&1 == 0, // bit 3: 0=online
		DrawerOpen: (b>>2)&1 == 1, // bit 2: 1=drawer open
	}
}

// ParseOfflineStatus parses the DLE EOT n=2 response byte.
// Bit layout:
//
//	bit 2: cover open (1=open)
//	bit 3: paper feed button (1=pressed)
//	bit 6: waiting for online (1=waiting)
func ParseOfflineStatus(b byte) Status {
	return Status{
		CoverOpen:        (b>>2)&1 == 1,
		PaperFeedButton:  (b>>3)&1 == 1,
		WaitingForOnline: (b>>6)&1 == 1,
	}
}

// ParseErrorStatus parses the DLE EOT n=3 response byte.
// Bit layout:
//
//	bit 2: recoverable error (1=error)
//	bit 3: autocutter error (1=error)
//	bit 5: unrecoverable error (1=error)
//	bit 6: auto-recoverable error (1=error)
func ParseErrorStatus(b byte) Status {
	return Status{
		RecoverableError:     (b>>2)&1 == 1,
		AutocutterError:      (b>>3)&1 == 1,
		UnrecoverableError:   (b>>5)&1 == 1,
		AutoRecoverableError: (b>>6)&1 == 1,
	}
}

// ParsePaperStatus parses the DLE EOT n=4 response byte.
// Bit layout:
//
//	bit 2-3: paper near-end sensor (11=near end)
//	bit 5-6: paper end sensor (11=paper end)
func ParsePaperStatus(b byte) Status {
	return Status{
		PaperNearEnd: (b>>2)&0x03 == 0x03,
		PaperEnd:     (b>>5)&0x03 == 0x03,
	}
}

// ErrorCode represents a specific printer error condition.
type ErrorCode int

const (
	ErrNone ErrorCode = iota
	ErrCoverOpen
	ErrPaperEnd
	ErrPaperNearEnd
	ErrCutterJam
	ErrOffline
	ErrUnrecoverable
)

func (c ErrorCode) String() string {
	switch c {
	case ErrNone:
		return "none"
	case ErrCoverOpen:
		return "cover_open"
	case ErrPaperEnd:
		return "paper_end"
	case ErrPaperNearEnd:
		return "paper_near_end"
	case ErrCutterJam:
		return "cutter_jam"
	case ErrOffline:
		return "offline"
	case ErrUnrecoverable:
		return "unrecoverable"
	default:
		return fmt.Sprintf("unknown(%d)", c)
	}
}

// PrinterError represents an error returned by the printer.
type PrinterError struct {
	Code    ErrorCode
	Status  Status
	Message string
}

var _ error = (*PrinterError)(nil)

// Error implements the error interface.
func (e *PrinterError) Error() string {
	if e == nil {
		return "printer error <nil>"
	}

	if e.Message == "" {
		return fmt.Sprintf("printer error [%s]", e.Code)
	}

	return fmt.Sprintf("printer error [%s]: %s", e.Code, e.Message)
}

// EvaluateStatus returns ok=true when the printer reports no fault conditions.
// If ok is false, reason contains a stable machine-readable identifier.
// PaperNearEnd is treated as a warning only and does not cause ok=false.
func EvaluateStatus(s Status) (ok bool, reason string) {
	switch {
	case !s.Online:
		return false, "offline"
	case s.CoverOpen:
		return false, "cover_open"
	case s.PaperEnd:
		return false, "paper_end"
	case s.RecoverableError:
		return false, "recoverable_error"
	case s.AutocutterError:
		return false, "autocutter_error"
	case s.UnrecoverableError:
		return false, "unrecoverable_error"
	case s.AutoRecoverableError:
		return false, "auto_recoverable_error"
	}
	return true, ""
}
