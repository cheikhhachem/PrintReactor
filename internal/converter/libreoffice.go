package converter

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// LibreOfficeConverter converts documents using LibreOffice in headless mode
type LibreOfficeConverter struct {
	execPath    string
	isAvailable bool
}

// NewLibreOfficeConverter creates a new LibreOffice converter
func NewLibreOfficeConverter() *LibreOfficeConverter {
	conv := &LibreOfficeConverter{}
	conv.execPath, conv.isAvailable = conv.findLibreOffice()
	return conv
}

// Name returns the unique identifier for this converter
func (c *LibreOfficeConverter) Name() string {
	return "libreoffice"
}

// DisplayName returns the human-readable name for this converter
func (c *LibreOfficeConverter) DisplayName() string {
	return "LibreOffice"
}

// SupportedTypes returns the file extensions this converter can handle
func (c *LibreOfficeConverter) SupportedTypes() []string {
	return []string{
		// Writer documents
		"docx", "doc", "dot", "dotx", "docm", "dotm", "odt", "ott", "rtf", "docm",
		// Calc spreadsheets
		"xlsx", "xls", "xlsm", "xlsb", "csv", "ods", "ots",
		// Impress presentations
		"pptx", "ppt", "pps", "ppsx", "pptm", "odp", "otp",
	}
}

// Available checks if LibreOffice is available on the system
func (c *LibreOfficeConverter) Available() bool {
	return c.isAvailable
}

// findLibreOffice locates the LibreOffice executable on the system
func (c *LibreOfficeConverter) findLibreOffice() (string, bool) {
	var possiblePaths []string

	switch runtime.GOOS {
	case "windows":
		possiblePaths = []string{
			"C:\\Program Files\\LibreOffice\\program\\soffice.exe",
			"C:\\Program Files (x86)\\LibreOffice\\program\\soffice.exe",
			"C:\\Program Files\\LibreOffice 7\\program\\soffice.exe",
			"C:\\Program Files (x86)\\LibreOffice 7\\program\\soffice.exe",
			"C:\\Program Files\\LibreOffice 24\\program\\soffice.exe",
			"C:\\Program Files (x86)\\LibreOffice 24\\program\\soffice.exe",
		}
	case "darwin": // macOS
		possiblePaths = []string{
			"/Applications/LibreOffice.app/Contents/MacOS/soffice",
		}
	case "linux":
		possiblePaths = []string{
			"/usr/bin/libreoffice",
			"/usr/bin/soffice",
			"/usr/local/bin/libreoffice",
			"/usr/local/bin/soffice",
			"/opt/libreoffice/program/soffice",
			"/snap/bin/libreoffice",
		}
	default:
		return "", false
	}

	// Check all possible paths
	for _, path := range possiblePaths {
		if _, err := os.Stat(path); err == nil {
			fmt.Printf("Found LibreOffice at: %s\n", path)
			return path, true
		}
	}

	// Try PATH lookup as fallback
	if path, err := exec.LookPath("soffice"); err == nil {
		fmt.Printf("Found LibreOffice in PATH: %s\n", path)
		return path, true
	}
	if path, err := exec.LookPath("libreoffice"); err == nil {
		fmt.Printf("Found LibreOffice in PATH: %s\n", path)
		return path, true
	}

	fmt.Println("LibreOffice not found on system")
	return "", false
}

// ConvertToPDF converts a document to PDF using LibreOffice headless mode
func (c *LibreOfficeConverter) ConvertToPDF(inputPath, outputPath string) error {
	if !c.isAvailable {
		return fmt.Errorf("LibreOffice is not available")
	}

	fmt.Printf("Converting with LibreOffice: %s -> %s\n", inputPath, outputPath)

	// Get absolute paths
	absInputPath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute input path: %w", err)
	}

	absOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute output path: %w", err)
	}

	// Get output directory
	outputDir := filepath.Dir(absOutputPath)

	// LibreOffice command-line arguments:
	// --headless: Run without GUI
	// --convert-to pdf: Convert to PDF format
	// --outdir: Output directory
	// --norestore: Don't restore previous session
	// --nofirststartwizard: Skip first-time wizard
	// --nologo: Don't show splash screen (faster startup)
	// --nolockcheck: Don't check for file locks (headless safe)
	args := []string{
		"--headless",
		"--convert-to", "pdf",
		"--outdir", outputDir,
		"--norestore",
		"--nofirststartwizard",
		"--nologo",
		"--nolockcheck",
		absInputPath,
	}

	// Create command
	cmd := exec.Command(c.execPath, args...)

	// Set timeout to prevent hanging
	timeout := 120 * time.Second
	timer := time.AfterFunc(timeout, func() {
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
	})
	defer timer.Stop()

	// Run conversion
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("LibreOffice conversion failed: %w, output: %s", err, string(output))
	}

	// LibreOffice creates the PDF with the same base name as input
	// e.g., "document.docx" -> "document.pdf"
	expectedPDFName := strings.TrimSuffix(filepath.Base(absInputPath), filepath.Ext(absInputPath)) + ".pdf"
	generatedPDFPath := filepath.Join(outputDir, expectedPDFName)

	// Wait for PDF file to be created (with timeout)
	maxWait := 10 * time.Second
	checkInterval := 100 * time.Millisecond
	elapsed := time.Duration(0)

	for elapsed < maxWait {
		if stat, err := os.Stat(generatedPDFPath); err == nil && stat.Size() > 0 {
			// File exists and has content, wait a tiny bit more for write completion
			time.Sleep(100 * time.Millisecond)
			break
		}
		time.Sleep(checkInterval)
		elapsed += checkInterval
	}

	// Check if the PDF was created
	if _, err := os.Stat(generatedPDFPath); os.IsNotExist(err) {
		return fmt.Errorf("LibreOffice did not create PDF file: %s", generatedPDFPath)
	}

	// If the generated PDF path is different from desired output path, rename it
	if generatedPDFPath != absOutputPath {
		err = os.Rename(generatedPDFPath, absOutputPath)
		if err != nil {
			// If rename fails, try copying
			if copyErr := copyFile(generatedPDFPath, absOutputPath); copyErr != nil {
				return fmt.Errorf("failed to move PDF to desired location: %w", err)
			}
			os.Remove(generatedPDFPath) // Clean up original
		}
	}

	// Verify the final PDF exists and has content
	if stat, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		return fmt.Errorf("PDF file was not created")
	} else if stat.Size() == 0 {
		return fmt.Errorf("PDF file is empty")
	} else {
		fmt.Printf("PDF created successfully: %d bytes\n", stat.Size())
	}

	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = destFile.ReadFrom(sourceFile)
	return err
}
