//go:build !windows

package printer

import (
	"fmt"
	"os/exec"
	"runtime"
)

// printPDFPlatform prints a PDF on Linux/Mac using CUPS
func printPDFPlatform(filePath string, printerName string) error {
	switch runtime.GOOS {
	case "linux", "darwin":
		return printViaCUPS(filePath, printerName)
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// printViaCUPS prints a PDF using CUPS (works on Linux and macOS)
func printViaCUPS(filePath string, printerName string) error {
	// Check if CUPS is available
	if _, err := exec.LookPath("lp"); err != nil {
		return fmt.Errorf("CUPS not found - please install CUPS printing system")
	}

	// Use lp command (standard CUPS command)
	cmd := exec.Command("lp", "-d", printerName, filePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to print: %w, output: %s", err, string(output))
	}

	return nil
}
