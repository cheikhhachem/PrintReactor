//go:build windows

package printer

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"github.com/godoes/printers"
	"golang.org/x/sys/windows"
)

const (
	SW_HIDE = 0
)

var (
	shell32           = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

// printPDFPlatform prints a PDF on Windows using a cascading fallback system
func printPDFPlatform(filePath string, printerName string) error {

	// Method 2: Try Shell Print Verb (fallback for legacy printers)
	err := printViaShellPrint(filePath, printerName)
	if err == nil {
		return nil
	}

	// Method 1: Try RAW mode via printers library (fastest, works for modern printers)
	err = printViaRawMode(filePath, printerName)
	if err == nil {
		return nil
	}

	// Method 3: Try PowerShell (final fallback, most compatible)
	err = printViaPowerShell(filePath, printerName)
	if err == nil {
		return nil
	}

	// All methods failed
	return fmt.Errorf("all print methods failed for printer %s", printerName)
}

// printViaRawMode uses the printers library with RAW datatype
func printViaRawMode(filePath string, printerName string) error {
	// Open the printer
	p, err := printers.Open(printerName)
	if err != nil {
		return fmt.Errorf("failed to open printer: %w", err)
	}
	defer p.Close()

	// Read the PDF file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	// Check if file is empty or corrupted
	if len(data) == 0 {
		return fmt.Errorf("file is empty or corrupted")
	}

	// Start a raw document (uses "RAW" or "XPS_PASS" depending on driver)
	err = p.StartDocument(filePath, "RAW")
	if err != nil {
		return fmt.Errorf("failed to start document: %w", err)
	}
	defer p.EndDocument()

	// Add page handling (some printers might need this)
	err = p.StartPage()
	if err != nil {
		return fmt.Errorf("failed to start page: %w", err)
	}

	_, err = p.Write(data)
	if err != nil {
		return fmt.Errorf("failed to write to printer: %w", err)
	}

	err = p.EndPage()
	if err != nil {
		return fmt.Errorf("failed to end page: %w", err)
	}

	return nil
}

// printViaShellPrint uses Windows Shell Print Verb (works with legacy printers)
func printViaShellPrint(filePath string, printerName string) error {
	// Convert strings to UTF-16
	filePathUTF16, err := syscall.UTF16PtrFromString(filePath)
	if err != nil {
		return fmt.Errorf("failed to convert file path: %w", err)
	}

	verbUTF16, err := syscall.UTF16PtrFromString("print")
	if err != nil {
		return fmt.Errorf("failed to convert verb: %w", err)
	}

	printerUTF16, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		return fmt.Errorf("failed to convert printer name: %w", err)
	}

	// Call ShellExecuteW
	ret, _, err := procShellExecuteW.Call(
		0,                                      // hwnd
		uintptr(unsafe.Pointer(verbUTF16)),     // operation: "print"
		uintptr(unsafe.Pointer(filePathUTF16)), // file
		uintptr(unsafe.Pointer(printerUTF16)),  // parameters: printer name
		0,                                      // directory
		SW_HIDE,                                // show command
	)

	if ret <= 32 {
		return fmt.Errorf("ShellExecute failed with code: %d, error: %w", ret, err)
	}

	return nil
}

// printViaPowerShell uses PowerShell Start-Process with PrintTo verb (most compatible)
func printViaPowerShell(filePath string, printerName string) error {
	script := fmt.Sprintf(`Start-Process -FilePath "%s" -ArgumentList '"%s"' -Verb PrintTo`, filePath, printerName)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("PowerShell print failed: %w, output: %s", err, string(output))
	}

	return nil
}
