package converter

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jung-kurt/gofpdf"
)

// TextConverter converts plain text files to PDF using gofpdf
type TextConverter struct {
	isAvailable bool
}

// NewTextConverter creates a new TextConverter
func NewTextConverter() *TextConverter {
	return &TextConverter{
		isAvailable: true, // Always available, no external dependencies
	}
}

// Name returns the unique identifier for this converter
func (c *TextConverter) Name() string {
	return "text"
}

// DisplayName returns the human-readable name for this converter
func (c *TextConverter) DisplayName() string {
	return "Plain Text (Built-in)"
}

// SupportedTypes returns the file extensions this converter can handle
func (c *TextConverter) SupportedTypes() []string {
	return []string{"txt", "log", "md", "csv", "json", "xml", "yaml", "yml", "ini", "conf", "cfg", "rtf", "html", "htm", "mht", "mhtml"}
}

// Available checks if this converter is available
func (c *TextConverter) Available() bool {
	return c.isAvailable
}

// ConvertToPDF converts a text file to PDF
func (c *TextConverter) ConvertToPDF(inputPath, outputPath string) error {
	// Read the text file
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read text file: %w", err)
	}

	// Create a new PDF
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)

	// Add a page
	pdf.AddPage()

	// Set font
	pdf.SetFont("Courier", "", 10)

	// Get the base filename for header
	filename := filepath.Base(inputPath)
	pdf.SetFont("Arial", "B", 12)
	pdf.Cell(0, 10, filename)
	pdf.Ln(15)

	// Reset font for content
	pdf.SetFont("Courier", "", 9)

	// Write content line by line
	lines := splitLines(string(content))
	lineHeight := 5.0

	for _, line := range lines {
		// Handle empty lines
		if line == "" {
			pdf.Ln(lineHeight)
			continue
		}

		// Write the line with MultiCell for word wrapping
		pdf.MultiCell(0, lineHeight, line, "", "", false)
	}

	// Save the PDF
	err = pdf.OutputFileAndClose(outputPath)
	if err != nil {
		return fmt.Errorf("failed to save PDF: %w", err)
	}

	return nil
}

// splitLines splits content into lines
func splitLines(content string) []string {
	var lines []string

	// Use a simple approach
	var currentLine string
	for _, char := range content {
		if char == '\n' {
			lines = append(lines, currentLine)
			currentLine = ""
		} else if char != '\r' {
			currentLine += string(char)
		}
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return lines
}
