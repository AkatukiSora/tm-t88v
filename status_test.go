package tmt88v

import (
	"testing"
)

// TestParsePrinterStatus tests the ParsePrinterStatus function with specific bit patterns.
func TestParsePrinterStatus(t *testing.T) {
	tests := []struct {
		name       string
		byte       byte
		wantOnline bool
		wantDrawer bool
	}{
		{
			name:       "0x16 (0b00010110): Online=true, DrawerOpen=true",
			byte:       0x16, // bit3=0 (online), bit2=1 (drawer open)
			wantOnline: true,
			wantDrawer: true,
		},
		{
			name:       "0x1E (0b00011110): Online=false, DrawerOpen=true",
			byte:       0x1E, // bit3=1 (offline), bit2=1 (drawer open)
			wantOnline: false,
			wantDrawer: true,
		},
		{
			name:       "0x12 (0b00010010): Online=true, DrawerOpen=false",
			byte:       0x12, // bit3=0 (online), bit2=0 (drawer closed)
			wantOnline: true,
			wantDrawer: false,
		},
		{
			name:       "0x1A (0b00011010): Online=false, DrawerOpen=false",
			byte:       0x1A, // bit3=1 (offline), bit2=0 (drawer closed)
			wantOnline: false,
			wantDrawer: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := ParsePrinterStatus(tt.byte)
			if status.Online != tt.wantOnline {
				t.Errorf("Online: got %v, want %v", status.Online, tt.wantOnline)
			}
			if status.DrawerOpen != tt.wantDrawer {
				t.Errorf("DrawerOpen: got %v, want %v", status.DrawerOpen, tt.wantDrawer)
			}
		})
	}
}

// TestParseOfflineStatus tests the ParseOfflineStatus function.
func TestParseOfflineStatus(t *testing.T) {
	tests := []struct {
		name              string
		byte              byte
		wantCoverOpen     bool
		wantPaperFeed     bool
		wantWaitingOnline bool
	}{
		{
			name:              "0x04 (bit2=1): CoverOpen=true",
			byte:              0x04,
			wantCoverOpen:     true,
			wantPaperFeed:     false,
			wantWaitingOnline: false,
		},
		{
			name:              "0x08 (bit3=1): PaperFeedButton=true",
			byte:              0x08,
			wantCoverOpen:     false,
			wantPaperFeed:     true,
			wantWaitingOnline: false,
		},
		{
			name:              "0x40 (bit6=1): WaitingForOnline=true",
			byte:              0x40,
			wantCoverOpen:     false,
			wantPaperFeed:     false,
			wantWaitingOnline: true,
		},
		{
			name:              "0x4C (bits 2,3,6=1): All true",
			byte:              0x4C,
			wantCoverOpen:     true,
			wantPaperFeed:     true,
			wantWaitingOnline: true,
		},
		{
			name:              "0x00: All false",
			byte:              0x00,
			wantCoverOpen:     false,
			wantPaperFeed:     false,
			wantWaitingOnline: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := ParseOfflineStatus(tt.byte)
			if status.CoverOpen != tt.wantCoverOpen {
				t.Errorf("CoverOpen: got %v, want %v", status.CoverOpen, tt.wantCoverOpen)
			}
			if status.PaperFeedButton != tt.wantPaperFeed {
				t.Errorf("PaperFeedButton: got %v, want %v", status.PaperFeedButton, tt.wantPaperFeed)
			}
			if status.WaitingForOnline != tt.wantWaitingOnline {
				t.Errorf("WaitingForOnline: got %v, want %v", status.WaitingForOnline, tt.wantWaitingOnline)
			}
		})
	}
}

// TestParseErrorStatus tests the ParseErrorStatus function.
func TestParseErrorStatus(t *testing.T) {
	tests := []struct {
		name                string
		byte                byte
		wantRecoverable     bool
		wantAutocutter      bool
		wantUnrecoverable   bool
		wantAutoRecoverable bool
	}{
		{
			name:                "0x04 (bit2=1): RecoverableError=true",
			byte:                0x04,
			wantRecoverable:     true,
			wantAutocutter:      false,
			wantUnrecoverable:   false,
			wantAutoRecoverable: false,
		},
		{
			name:                "0x08 (bit3=1): AutocutterError=true",
			byte:                0x08,
			wantRecoverable:     false,
			wantAutocutter:      true,
			wantUnrecoverable:   false,
			wantAutoRecoverable: false,
		},
		{
			name:                "0x20 (bit5=1): UnrecoverableError=true",
			byte:                0x20,
			wantRecoverable:     false,
			wantAutocutter:      false,
			wantUnrecoverable:   true,
			wantAutoRecoverable: false,
		},
		{
			name:                "0x40 (bit6=1): AutoRecoverableError=true",
			byte:                0x40,
			wantRecoverable:     false,
			wantAutocutter:      false,
			wantUnrecoverable:   false,
			wantAutoRecoverable: true,
		},
		{
			name:                "0x6C (bits 2,3,5,6=1): All true",
			byte:                0x6C,
			wantRecoverable:     true,
			wantAutocutter:      true,
			wantUnrecoverable:   true,
			wantAutoRecoverable: true,
		},
		{
			name:                "0x00: All false",
			byte:                0x00,
			wantRecoverable:     false,
			wantAutocutter:      false,
			wantUnrecoverable:   false,
			wantAutoRecoverable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := ParseErrorStatus(tt.byte)
			if status.RecoverableError != tt.wantRecoverable {
				t.Errorf("RecoverableError: got %v, want %v", status.RecoverableError, tt.wantRecoverable)
			}
			if status.AutocutterError != tt.wantAutocutter {
				t.Errorf("AutocutterError: got %v, want %v", status.AutocutterError, tt.wantAutocutter)
			}
			if status.UnrecoverableError != tt.wantUnrecoverable {
				t.Errorf("UnrecoverableError: got %v, want %v", status.UnrecoverableError, tt.wantUnrecoverable)
			}
			if status.AutoRecoverableError != tt.wantAutoRecoverable {
				t.Errorf("AutoRecoverableError: got %v, want %v", status.AutoRecoverableError, tt.wantAutoRecoverable)
			}
		})
	}
}

// TestParsePaperStatus tests the ParsePaperStatus function.
func TestParsePaperStatus(t *testing.T) {
	tests := []struct {
		name         string
		byte         byte
		wantNearEnd  bool
		wantPaperEnd bool
	}{
		{
			name:         "0x0C (bits 2-3 = 11): PaperNearEnd=true",
			byte:         0x0C,
			wantNearEnd:  true,
			wantPaperEnd: false,
		},
		{
			name:         "0x60 (bits 5-6 = 11): PaperEnd=true",
			byte:         0x60,
			wantNearEnd:  false,
			wantPaperEnd: true,
		},
		{
			name:         "0x6C (bits 2-3 and 5-6 = 11): Both true",
			byte:         0x6C,
			wantNearEnd:  true,
			wantPaperEnd: true,
		},
		{
			name:         "0x00: All false",
			byte:         0x00,
			wantNearEnd:  false,
			wantPaperEnd: false,
		},
		{
			name:         "0x04 (bits 2-3 = 01): PaperNearEnd=false",
			byte:         0x04,
			wantNearEnd:  false,
			wantPaperEnd: false,
		},
		{
			name:         "0x20 (bits 5-6 = 01): PaperEnd=false",
			byte:         0x20,
			wantNearEnd:  false,
			wantPaperEnd: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := ParsePaperStatus(tt.byte)
			if status.PaperNearEnd != tt.wantNearEnd {
				t.Errorf("PaperNearEnd: got %v, want %v", status.PaperNearEnd, tt.wantNearEnd)
			}
			if status.PaperEnd != tt.wantPaperEnd {
				t.Errorf("PaperEnd: got %v, want %v", status.PaperEnd, tt.wantPaperEnd)
			}
		})
	}
}

// TestPrinterErrorImplementsError tests that PrinterError implements the error interface.
func TestPrinterErrorImplementsError(t *testing.T) {
	// This test verifies that PrinterError implements the error interface.
	var _ error = (*PrinterError)(nil)
}

// TestPrinterErrorError tests the Error() method of PrinterError.
func TestPrinterErrorError(t *testing.T) {
	tests := []struct {
		name    string
		err     *PrinterError
		wantMsg string
	}{
		{
			name: "ErrNone with message",
			err: &PrinterError{
				Code:    ErrNone,
				Message: "no error",
			},
			wantMsg: "printer error [none]: no error",
		},
		{
			name: "ErrCoverOpen with message",
			err: &PrinterError{
				Code:    ErrCoverOpen,
				Message: "cover is open",
			},
			wantMsg: "printer error [cover_open]: cover is open",
		},
		{
			name: "ErrPaperEnd with message",
			err: &PrinterError{
				Code:    ErrPaperEnd,
				Message: "paper is out",
			},
			wantMsg: "printer error [paper_end]: paper is out",
		},
		{
			name: "ErrUnrecoverable with message",
			err: &PrinterError{
				Code:    ErrUnrecoverable,
				Message: "unrecoverable error occurred",
			},
			wantMsg: "printer error [unrecoverable]: unrecoverable error occurred",
		},
		{
			name: "Unknown code with empty message",
			err: &PrinterError{
				Code: ErrorCode(99),
			},
			wantMsg: "printer error [unknown(99)]",
		},
		{
			name:    "Nil receiver",
			err:     nil,
			wantMsg: "printer error <nil>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.wantMsg {
				t.Errorf("Error(): got %q, want %q", got, tt.wantMsg)
			}
			if got == "" {
				t.Errorf("Error(): returned empty string")
			}
		})
	}
}

func TestStrictStatusEvaluator_AllClear(t *testing.T) {
	s := Status{Online: true}
	ok, reason := EvaluateStatus(s)
	if !ok {
		t.Fatalf("expected ok=true for all-clear status, got reason=%q", reason)
	}
	if reason != "" {
		t.Fatalf("expected empty reason for all-clear, got %q", reason)
	}
}

func TestStrictStatusEvaluator_FaultMatrix(t *testing.T) {
	tests := []struct {
		name   string
		status Status
		want   string
	}{
		{"offline", Status{Online: false}, "offline"},
		{"cover_open", Status{Online: true, CoverOpen: true}, "cover_open"},
		{"paper_end", Status{Online: true, PaperEnd: true}, "paper_end"},
		{"recoverable_error", Status{Online: true, RecoverableError: true}, "recoverable_error"},
		{"autocutter_error", Status{Online: true, AutocutterError: true}, "autocutter_error"},
		{"unrecoverable_error", Status{Online: true, UnrecoverableError: true}, "unrecoverable_error"},
		{"auto_recoverable_error", Status{Online: true, AutoRecoverableError: true}, "auto_recoverable_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, reason := EvaluateStatus(tt.status)
			if ok {
				t.Fatalf("expected ok=false for %s", tt.name)
			}
			if reason != tt.want {
				t.Fatalf("EvaluateStatus reason = %q, want %q", reason, tt.want)
			}
		})
	}
}
