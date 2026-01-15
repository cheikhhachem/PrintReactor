package converter

import (
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/jung-kurt/gofpdf"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// ImageConverter converts image files to PDF using gofpdf
type ImageConverter struct {
	isAvailable bool
}

// NewImageConverter creates a new ImageConverter
func NewImageConverter() *ImageConverter {
	return &ImageConverter{
		isAvailable: true, // Always available, uses Go's built-in image support
	}
}

// Name returns the unique identifier for this converter
func (c *ImageConverter) Name() string {
	return "image"
}

// DisplayName returns the human-readable name for this converter
func (c *ImageConverter) DisplayName() string {
	return "Images (Built-in)"
}

// SupportedTypes returns the file extensions this converter can handle
func (c *ImageConverter) SupportedTypes() []string {
	return []string{"jpg", "jpeg", "png", "gif", "bmp", "tiff", "tif", "webp"}
}

// Available checks if this converter is available
func (c *ImageConverter) Available() bool {
	return c.isAvailable
}

// ConvertToPDF converts an image file to PDF
func (c *ImageConverter) ConvertToPDF(inputPath, outputPath string) error {
	// Open and decode the image to get dimensions
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}
	defer file.Close()

	img, _, err := image.DecodeConfig(file)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}
	file.Close()

	// Create a new PDF without compression for faster processing
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetCompression(false) // Disable PDF compression for speed

	// A4 dimensions in mm
	pageWidth := 210.0
	pageHeight := 297.0
	margin := 10.0
	maxWidth := pageWidth - 2*margin
	maxHeight := pageHeight - 2*margin

	// Calculate scaling to fit image on page while maintaining aspect ratio
	imgWidth := float64(img.Width)
	imgHeight := float64(img.Height)

	scaleWidth := maxWidth / imgWidth
	scaleHeight := maxHeight / imgHeight
	scale := scaleWidth
	if scaleHeight < scaleWidth {
		scale = scaleHeight
	}

	finalWidth := imgWidth * scale
	finalHeight := imgHeight * scale

	// Center the image on the page
	x := (pageWidth - finalWidth) / 2
	y := (pageHeight - finalHeight) / 2

	// Add a page
	pdf.AddPage()

	// Determine image type for gofpdf
	ext := strings.ToLower(filepath.Ext(inputPath))
	var imageType string
	var needsConversion bool

	switch ext {
	case ".jpg", ".jpeg":
		imageType = "JPEG"
	case ".png":
		imageType = "PNG"
	case ".gif":
		imageType = "GIF"
	case ".bmp", ".tiff", ".tif", ".webp":
		// gofpdf doesn't support BMP/TIFF/WEBP directly, convert to PNG first
		imageType = "PNG"
		needsConversion = true
	default:
		return fmt.Errorf("unsupported image format: %s", ext)
	}

	// Handle BMP/TIFF/WEBP conversion to PNG
	finalInputPath := inputPath
	if needsConversion {
		fmt.Printf("Converting %s format to PNG...\n", ext)
		// Reopen and decode the full image
		file, err := os.Open(inputPath)
		if err != nil {
			return fmt.Errorf("failed to reopen image: %w", err)
		}
		decodedImg, _, err := image.Decode(file)
		file.Close()
		if err != nil {
			return fmt.Errorf("failed to decode image: %w", err)
		}

		// Create temporary PNG file
		tempPNG := strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + "_temp.png"
		tempFile, err := os.Create(tempPNG)
		if err != nil {
			return fmt.Errorf("failed to create temp PNG: %w", err)
		}

		// Convert to RGBA (8-bit) if needed to handle 16-bit images
		bounds := decodedImg.Bounds()
		rgba := image.NewRGBA(bounds)
		draw.Draw(rgba, bounds, decodedImg, bounds.Min, draw.Src)

		fmt.Println("Encoding to PNG...")

		// Use no compression for fastest encoding (still lossless)
		encoder := &png.Encoder{
			CompressionLevel: png.NoCompression,
		}
		err = encoder.Encode(tempFile, rgba)
		tempFile.Close()
		if err != nil {
			os.Remove(tempPNG)
			return fmt.Errorf("failed to encode PNG: %w", err)
		}

		finalInputPath = tempPNG
		defer os.Remove(tempPNG)
	}

	// Register and add the image
	imageOptions := gofpdf.ImageOptions{
		ImageType: imageType,
		ReadDpi:   true,
	}

	pdf.ImageOptions(finalInputPath, x, y, finalWidth, finalHeight, false, imageOptions, 0, "")

	// Save the PDF
	err = pdf.OutputFileAndClose(outputPath)
	if err != nil {
		return fmt.Errorf("failed to save PDF: %w", err)
	}

	return nil
}
