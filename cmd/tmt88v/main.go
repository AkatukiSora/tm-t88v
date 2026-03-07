package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"strings"
	"time"

	"github.com/AkatukiSora/tm-t88v"
	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
)

const defaultDevicePath = "/dev/usb/lp0"

var errHelpRequested = errors.New("help requested")

type globalOptions struct {
	device string
	usb    bool
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	defaults, rest, err := parseLeadingGlobalFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		printRootHelp(os.Stderr)
		return 2
	}

	if len(rest) == 0 {
		printRootHelp(os.Stdout)
		return 0
	}

	if rest[0] == "help" {
		if len(rest) == 1 {
			printRootHelp(os.Stdout)
			return 0
		}

		if err := printCommandHelpByName(rest[1], os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 2
		}
		return 0
	}

	command := rest[0]
	commandArgs := rest[1:]

	switch command {
	case "status":
		cfg, positional, err := parseCommandFlags("status", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) != 0 {
			fmt.Fprintf(os.Stderr, "Error: status accepts no arguments\n\n")
			printStatusHelp(os.Stderr)
			return 2
		}

		status, err := readStatus(cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		printStatus(os.Stdout, status)
		return 0

	case "test-print":
		cfg, positional, err := parseCommandFlags("test-print", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) != 0 {
			fmt.Fprintf(os.Stderr, "Error: test-print accepts no arguments\n\n")
			printTestPrintHelp(os.Stderr)
			return 2
		}

		if err := runTestPrint(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "print-text":
		cfg, positional, err := parseCommandFlags("print-text", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) == 0 {
			fmt.Fprintf(os.Stderr, "Error: print-text requires text\n\n")
			printPrintTextHelp(os.Stderr)
			return 2
		}

		text := strings.Join(positional, " ")
		if err := runPrintCommand(cfg, func(p *tmt88v.Printer) error {
			if err := p.PrintText(text + "\n"); err != nil {
				return fmt.Errorf("print text: %w", err)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "print-image":
		cfg, positional, err := parseCommandFlags("print-image", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) != 1 {
			fmt.Fprintf(os.Stderr, "Error: print-image requires exactly one image file path\n\n")
			printPrintImageHelp(os.Stderr)
			return 2
		}

		if err := runPrintImage(cfg, positional[0]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "print-barcode":
		cfg, positional, err := parseCommandFlags("print-barcode", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) < 2 {
			fmt.Fprintf(os.Stderr, "Error: print-barcode requires <type> and <data>\n\n")
			printPrintBarcodeHelp(os.Stderr)
			return 2
		}

		system, err := parseBarcodeSystem(positional[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 2
		}

		barcodeData := strings.Join(positional[1:], " ")
		if err := runPrintCommand(cfg, func(p *tmt88v.Printer) error {
			if err := p.PrintBarcode(system, []byte(barcodeData)); err != nil {
				return fmt.Errorf("print barcode: %w", err)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "print-qr":
		cfg, positional, err := parseCommandFlags("print-qr", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) == 0 {
			fmt.Fprintf(os.Stderr, "Error: print-qr requires data\n\n")
			printPrintQRHelp(os.Stderr)
			return 2
		}

		qrData := strings.Join(positional, " ")
		if err := runPrintCommand(cfg, func(p *tmt88v.Printer) error {
			if err := p.PrintQRCode([]byte(qrData)); err != nil {
				return fmt.Errorf("print QR code: %w", err)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "cut":
		cfg, positional, err := parseCommandFlags("cut", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) != 0 {
			fmt.Fprintf(os.Stderr, "Error: cut accepts no arguments\n\n")
			printCutHelp(os.Stderr)
			return 2
		}

		if err := runPrintCommand(cfg, func(p *tmt88v.Printer) error {
			if err := p.Cut(); err != nil {
				return fmt.Errorf("cut paper: %w", err)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	case "drawer":
		cfg, positional, err := parseCommandFlags("drawer", commandArgs, defaults)
		if err != nil {
			return handleCommandParseError(command, err)
		}
		if len(positional) != 0 {
			fmt.Fprintf(os.Stderr, "Error: drawer accepts no arguments\n\n")
			printDrawerHelp(os.Stderr)
			return 2
		}

		if err := runPrintCommand(cfg, func(p *tmt88v.Printer) error {
			if err := p.OpenDrawer(); err != nil {
				return fmt.Errorf("open drawer: %w", err)
			}
			return nil
		}); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		return 0

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown subcommand %q\n\n", command)
		printRootHelp(os.Stderr)
		return 2
	}
}

func handleCommandParseError(command string, err error) int {
	if errors.Is(err, errHelpRequested) {
		if helpErr := printCommandHelpByName(command, os.Stdout); helpErr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", helpErr)
			return 2
		}
		return 0
	}

	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	return 2
}

func parseLeadingGlobalFlags(args []string) (globalOptions, []string, error) {
	cfg := globalOptions{device: defaultDevicePath}

	for i := 0; i < len(args); i++ {
		arg := args[i]

		switch {
		case arg == "-h" || arg == "--help":
			return cfg, nil, nil
		case arg == "-u" || arg == "--usb":
			cfg.usb = true
		case arg == "-d" || arg == "--device":
			if i+1 >= len(args) {
				return cfg, nil, fmt.Errorf("flag %q requires a value", arg)
			}
			i++
			cfg.device = args[i]
		case strings.HasPrefix(arg, "--device="):
			value := strings.TrimPrefix(arg, "--device=")
			if value == "" {
				return cfg, nil, errors.New("--device requires a non-empty value")
			}
			cfg.device = value
		case strings.HasPrefix(arg, "-d="):
			value := strings.TrimPrefix(arg, "-d=")
			if value == "" {
				return cfg, nil, errors.New("-d requires a non-empty value")
			}
			cfg.device = value
		case arg == "--":
			return cfg, args[i+1:], nil
		case strings.HasPrefix(arg, "-"):
			return cfg, nil, fmt.Errorf("unknown global flag %q", arg)
		default:
			return cfg, args[i:], nil
		}
	}

	return cfg, nil, nil
}

func parseCommandFlags(command string, args []string, defaults globalOptions) (globalOptions, []string, error) {
	cfg := defaults
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.device, "d", cfg.device, "printer device path")
	fs.StringVar(&cfg.device, "device", cfg.device, "printer device path")
	fs.BoolVar(&cfg.usb, "u", cfg.usb, "connect via USB transport (requires libusb build)")
	fs.BoolVar(&cfg.usb, "usb", cfg.usb, "connect via USB transport (requires libusb build)")

	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return cfg, nil, errHelpRequested
		}
		return cfg, nil, fmt.Errorf("parse %s flags: %w", command, err)
	}

	return cfg, fs.Args(), nil
}

func printRootHelp(out *os.File) {
	fmt.Fprintf(out, "Usage:\n")
	fmt.Fprintf(out, "  tmt88v [global flags] <subcommand> [args]\n\n")
	fmt.Fprintf(out, "Global flags:\n")
	fmt.Fprintf(out, "  -d, --device string   printer device path (default %q)\n", defaultDevicePath)
	fmt.Fprintf(out, "  -u, --usb             connect via USB transport (requires libusb build)\n\n")
	fmt.Fprintf(out, "Subcommands:\n")
	fmt.Fprintf(out, "  status                              show printer status\n")
	fmt.Fprintf(out, "  test-print                          print a test receipt\n")
	fmt.Fprintf(out, "  print-text <text>                   print text\n")
	fmt.Fprintf(out, "  print-image <file>                  print an image file\n")
	fmt.Fprintf(out, "  print-barcode <type> <data>         print a barcode\n")
	fmt.Fprintf(out, "  print-qr <data>                     print a QR code\n")
	fmt.Fprintf(out, "  cut                                 perform full paper cut\n")
	fmt.Fprintf(out, "  drawer                              open cash drawer\n\n")
	fmt.Fprintf(out, "Use `tmt88v help <subcommand>` for command-specific help.\n")
}

func printCommandHelpByName(command string, out *os.File) error {
	switch command {
	case "status":
		printStatusHelp(out)
	case "test-print":
		printTestPrintHelp(out)
	case "print-text":
		printPrintTextHelp(out)
	case "print-image":
		printPrintImageHelp(out)
	case "print-barcode":
		printPrintBarcodeHelp(out)
	case "print-qr":
		printPrintQRHelp(out)
	case "cut":
		printCutHelp(out)
	case "drawer":
		printDrawerHelp(out)
	default:
		return fmt.Errorf("unknown subcommand %q", command)
	}

	return nil
}

func printCommonFlagHelp(out *os.File) {
	fmt.Fprintf(out, "Global flags (available for every subcommand):\n")
	fmt.Fprintf(out, "  -d, --device string   printer device path (default %q)\n", defaultDevicePath)
	fmt.Fprintf(out, "  -u, --usb             connect via USB transport (requires libusb build)\n")
}

func printStatusHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v status [flags]\n\n")
	fmt.Fprintf(out, "Show current printer status (online, paper, cover, and errors).\n\n")
	printCommonFlagHelp(out)
}

func printTestPrintHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v test-print [flags]\n\n")
	fmt.Fprintf(out, "Print a test receipt with text, barcode, QR code, and cut command.\n\n")
	printCommonFlagHelp(out)
}

func printPrintTextHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v print-text [flags] <text>\n\n")
	fmt.Fprintf(out, "Print text as a single line.\n\n")
	printCommonFlagHelp(out)
}

func printPrintImageHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v print-image [flags] <file>\n\n")
	fmt.Fprintf(out, "Decode and print an image file (png/jpg/gif).\n\n")
	printCommonFlagHelp(out)
}

func printPrintBarcodeHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v print-barcode [flags] <type> <data>\n\n")
	fmt.Fprintf(out, "Print a barcode.\n")
	fmt.Fprintf(out, "Supported types: upca, upce, ean13, ean8, code39, itf, codabar, code93, code128\n\n")
	printCommonFlagHelp(out)
}

func printPrintQRHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v print-qr [flags] <data>\n\n")
	fmt.Fprintf(out, "Print a QR code.\n\n")
	printCommonFlagHelp(out)
}

func printCutHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v cut [flags]\n\n")
	fmt.Fprintf(out, "Perform a full paper cut.\n\n")
	printCommonFlagHelp(out)
}

func printDrawerHelp(out *os.File) {
	fmt.Fprintf(out, "Usage: tmt88v drawer [flags]\n\n")
	fmt.Fprintf(out, "Trigger cash drawer pulse.\n\n")
	printCommonFlagHelp(out)
}

func openPrinter(cfg globalOptions) (*tmt88v.Printer, error) {
	if cfg.usb {
		transport, err := tmt88v.OpenUSB()
		if err != nil {
			return nil, formatUSBOpenError(err)
		}

		printer, err := tmt88v.New(transport)
		if err != nil {
			_ = transport.Close()
			return nil, fmt.Errorf("create printer from USB transport: %w", err)
		}

		return printer, nil
	}

	printer, err := tmt88v.Open(cfg.device)
	if err != nil {
		return nil, fmt.Errorf("open printer device %q: %w", cfg.device, err)
	}

	return printer, nil
}

func formatUSBOpenError(err error) error {
	return fmt.Errorf("open USB transport code=%s: %w", tmt88v.USBPreflightCode(err), err)
}

// openPrinterFn is the function used to open a printer. It can be overridden in tests.
var openPrinterFn = openPrinter

func withPrinter(cfg globalOptions, fn func(*tmt88v.Printer) error) (err error) {
	p, err := openPrinterFn(cfg)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := p.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close printer: %w", closeErr)
		}
	}()

	err = fn(p)
	if err != nil {
		return err
	}

	return nil
}

func runPrintCommand(cfg globalOptions, action func(*tmt88v.Printer) error) error {
	if cfg.usb {
		return runUSBPrintCommand(cfg, action)
	}
	return withPrinter(cfg, func(p *tmt88v.Printer) error {
		if err := p.Init(); err != nil {
			return fmt.Errorf("initialize printer: %w", err)
		}

		if err := action(p); err != nil {
			return err
		}

		if err := p.Flush(); err != nil {
			return fmt.Errorf("flush printer: %w", err)
		}

		return nil
	})
}

// runUSBPrintCommand runs a print action via USB transport and performs strict
// post-print status verification using EvaluateStatus. It returns a non-zero
// error with a machine-readable reason code if the printer reports a fault.
func runUSBPrintCommand(cfg globalOptions, action func(*tmt88v.Printer) error) error {
	return withPrinter(cfg, func(p *tmt88v.Printer) error {
		if err := p.Init(); err != nil {
			return fmt.Errorf("initialize printer: %w", err)
		}

		if err := action(p); err != nil {
			return err
		}

		if err := p.Flush(); err != nil {
			return fmt.Errorf("flush printer: %w", err)
		}

		status, err := p.Status()
		if err != nil {
			return fmt.Errorf("post-print status check: %w", err)
		}
		if ok, reason := tmt88v.EvaluateStatus(status); !ok {
			return fmt.Errorf("post-print status fault: %s", reason)
		}

		return nil
	})
}

func readStatus(cfg globalOptions) (tmt88v.Status, error) {
	if !cfg.usb && strings.HasPrefix(cfg.device, "/dev/usb/lp") {
		return tmt88v.Status{}, fmt.Errorf("status requires USB transport: device %q is a usblp path; re-run with -u flag and a libusb build", cfg.device)
	}

	var status tmt88v.Status
	err := withPrinter(cfg, func(p *tmt88v.Printer) error {
		s, err := p.Status()
		if err != nil {
			return fmt.Errorf("query status: %w", err)
		}
		status = s
		return nil
	})
	if err != nil {
		return tmt88v.Status{}, err
	}

	return status, nil
}

func printStatus(out *os.File, status tmt88v.Status) {
	fmt.Fprintf(out, "Online: %t\n", status.Online)
	fmt.Fprintf(out, "Drawer Open: %t\n", status.DrawerOpen)
	fmt.Fprintf(out, "Cover Open: %t\n", status.CoverOpen)
	fmt.Fprintf(out, "Paper Feed Button: %t\n", status.PaperFeedButton)
	fmt.Fprintf(out, "Waiting For Online: %t\n", status.WaitingForOnline)
	fmt.Fprintf(out, "Recoverable Error: %t\n", status.RecoverableError)
	fmt.Fprintf(out, "Autocutter Error: %t\n", status.AutocutterError)
	fmt.Fprintf(out, "Unrecoverable Error: %t\n", status.UnrecoverableError)
	fmt.Fprintf(out, "Auto Recoverable Error: %t\n", status.AutoRecoverableError)
	fmt.Fprintf(out, "Paper Near End: %t\n", status.PaperNearEnd)
	fmt.Fprintf(out, "Paper End: %t\n", status.PaperEnd)
}

func runTestPrint(cfg globalOptions) error {
	return runPrintCommand(cfg, func(p *tmt88v.Printer) error {
		if err := p.Receipt().
			Header("TM-T88V Test Print").
			Text(time.Now().Format(time.RFC3339)).
			Separator("-").
			Text("Text: Hello from tm-t88v CLI").
			Barcode(escpos.BarcodeCODE128, "{B123456789").
			QRCode("https://github.com/AkatukiSora/tm-t88v").
			Cut().
			Print(); err != nil {
			return fmt.Errorf("print test receipt: %w", err)
		}
		return nil
	})
}

func runPrintImage(cfg globalOptions, path string) error {
	img, err := decodeImage(path)
	if err != nil {
		return err
	}

	return runPrintCommand(cfg, func(p *tmt88v.Printer) error {
		raster, err := imaging.ToRaster(img, imaging.ConvertOptions{})
		if err != nil {
			return fmt.Errorf("convert image to raster: %w", err)
		}

		if err := p.PrintImageFromRaster(raster, escpos.ImageModeNormal); err != nil {
			return fmt.Errorf("print image raster: %w", err)
		}

		return nil
	})
}

func decodeImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image file %q: %w", path, err)
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode image file %q: %w", path, err)
	}

	if format == "" {
		return nil, fmt.Errorf("decode image file %q: unknown image format", path)
	}

	return img, nil
}

func parseBarcodeSystem(value string) (escpos.BarcodeSystem, error) {
	normalized := strings.ToLower(value)
	normalized = strings.ReplaceAll(normalized, "-", "")
	normalized = strings.ReplaceAll(normalized, "_", "")

	switch normalized {
	case "upca":
		return escpos.BarcodeUPCA, nil
	case "upce":
		return escpos.BarcodeUPCE, nil
	case "ean13", "jan13":
		return escpos.BarcodeEAN13, nil
	case "ean8", "jan8":
		return escpos.BarcodeEAN8, nil
	case "code39":
		return escpos.BarcodeCODE39, nil
	case "itf":
		return escpos.BarcodeITF, nil
	case "codabar", "nw7":
		return escpos.BarcodeCODABAR, nil
	case "code93":
		return escpos.BarcodeCODE93, nil
	case "code128":
		return escpos.BarcodeCODE128, nil
	default:
		return 0, fmt.Errorf("unsupported barcode type %q; supported types: upca, upce, ean13, ean8, code39, itf, codabar, code93, code128", value)
	}
}
