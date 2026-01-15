//go:build !windows

package printer

import (
	"fmt"
	"os/exec"
	"strings"
)

func readPrinterNamesPlatform() ([]string, error) {
	// Use lpstat to list printers
	cmd := exec.Command("lpstat", "-p")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list printers: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	printers := []string{}
	for _, line := range lines {
		if strings.HasPrefix(line, "printer ") {
			// Extract printer name from "printer PrinterName is idle"
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				printers = append(printers, parts[1])
			}
		}
	}
	return printers, nil
}

func getDefaultPrinterPlatform() (string, error) {
	// Use lpstat -d to get default printer
	cmd := exec.Command("lpstat", "-d")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get default printer: %w", err)
	}

	// Parse "system default destination: PrinterName"
	line := strings.TrimSpace(string(output))
	parts := strings.Split(line, ": ")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[1]), nil
	}
	return "", fmt.Errorf("no default printer set")
}

func setDefaultPrinterPlatform(printerName string) error {
	// Use lpoptions to set default printer
	cmd := exec.Command("lpoptions", "-d", printerName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default printer: %w", err)
	}
	return nil
}

func getPrinterFormsPlatform(printerName string) ([]PrinterFormInfo, error) {
	// Not fully implemented for Linux - return empty list
	// Full implementation would require parsing CUPS PPD files
	return []PrinterFormInfo{}, nil
}

func getPrinterJobsPlatform(printerName string) ([]PrinterJobInfo, error) {
	// Not fully implemented for Linux - return empty list
	// Full implementation would require parsing lpstat output
	return []PrinterJobInfo{}, nil
}

func addCustomPaperSizePlatform(printerName, paperName string, widthMM, heightMM, leftMM, topMM uint32) error {
	// Not implemented for Linux
	return fmt.Errorf("custom paper sizes not supported on this platform")
}
