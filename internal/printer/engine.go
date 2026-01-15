package printer

import (
	"PrintReactor/internal/converter"
	"fmt"
	"os"
)

// PrintPDF prints a PDF file to the specified printer
func PrintPDF(filePath string, printerName string) (err error) {
	// Recover from panics to prevent app crashes
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("print operation failed: %v", r)
		}
	}()

	// Verify file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("file not found: %s", filePath)
	}

	return printPDFPlatform(filePath, printerName)
}

// CanPrintFile checks if a file type can be printed directly or via conversion
func CanPrintFile(fileType string) bool {
	// Check if it's directly printable (PDF)
	if fileType == "pdf" {
		return true
	}

	// Check if any converter can handle this type
	reg := converter.GetRegistry()
	return reg.CanConvert(fileType)
}
