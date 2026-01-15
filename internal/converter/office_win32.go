//go:build windows
// +build windows

package converter

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows/registry"
)

// OfficeWin32Converter uses Microsoft Office COM automation to convert documents
type OfficeWin32Converter struct {
	isAvailable      bool
	comInitialized   bool
	wordApp          *ole.IDispatch
	wordDocs         *ole.IDispatch
	excelApp         *ole.IDispatch
	excelWorkbooks   *ole.IDispatch
	pptApp           *ole.IDispatch
	pptPresentations *ole.IDispatch
}

// NewOfficeWin32Converter creates a new Win32 Office converter
func NewOfficeWin32Converter() *OfficeWin32Converter {
	conv := &OfficeWin32Converter{}
	// Check availability once during initialization
	conv.isAvailable = conv.checkAvailability()
	return conv
}

func (c *OfficeWin32Converter) Name() string {
	return "office_win32"
}

func (c *OfficeWin32Converter) DisplayName() string {
	return "Microsoft Office (COM)"
}

func (c *OfficeWin32Converter) SupportedTypes() []string {
	return []string{
		"docx", "doc", "dot", "dotx", "odt", "ott", "rtf", "docm",
		"xlsx", "xls", "xlsm", "xlsb", "csv", "ods", "ots",
		"pptx", "ppt", "pps", "ppsx", "pptm", "odp", "otp",
	}
}

func (c *OfficeWin32Converter) Available() bool {
	return c.isAvailable
}

// Cleanup closes any open Office applications
func (c *OfficeWin32Converter) Cleanup() {
	if c.wordApp != nil {
		fmt.Println("Closing Word application...")
		if c.wordDocs != nil {
			c.wordDocs.Release()
			c.wordDocs = nil
		}
		oleutil.CallMethod(c.wordApp, "Quit")
		c.wordApp.Release()
		c.wordApp = nil
		fmt.Println("Word application closed")
	}

	if c.excelApp != nil {
		fmt.Println("Closing Excel application...")
		if c.excelWorkbooks != nil {
			c.excelWorkbooks.Release()
			c.excelWorkbooks = nil
		}
		oleutil.CallMethod(c.excelApp, "Quit")
		c.excelApp.Release()
		c.excelApp = nil
		fmt.Println("Excel application closed")
	}

	if c.pptApp != nil {
		fmt.Println("Closing PowerPoint application...")
		if c.pptPresentations != nil {
			c.pptPresentations.Release()
			c.pptPresentations = nil
		}
		oleutil.CallMethod(c.pptApp, "Quit")
		c.pptApp.Release()
		c.pptApp = nil
		fmt.Println("PowerPoint application closed")
	}

	// Uninitialize COM and unlock thread if we initialized it
	if c.comInitialized {
		ole.CoUninitialize()
		runtime.UnlockOSThread()
		c.comInitialized = false
		fmt.Println("COM uninitialized")
	}
}

// checkAvailability checks if Office is installed (called only once during initialization)
func (c *OfficeWin32Converter) checkAvailability() bool {
	// Check if Office is installed by checking the Windows registry
	// This doesn't start Word - it just checks if it's installed

	// Try to open the Word Application CLSID key in registry
	// Word.Application CLSID: {000209FF-0000-0000-C000-000000000046}
	key, err := registry.OpenKey(registry.CLASSES_ROOT, `Word.Application\CLSID`, registry.QUERY_VALUE)
	if err != nil {
		// Word not registered, try alternative registry path
		key, err = registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Office`, registry.QUERY_VALUE)
		if err != nil {
			return false
		}
	}
	key.Close()

	return true
}

func (c *OfficeWin32Converter) ConvertToPDF(inputPath string, outputPath string) error {
	ext := filepath.Ext(inputPath)
	if ext == "" {
		return fmt.Errorf("no file extension found")
	}

	// Remove the dot from extension
	ext = ext[1:]

	switch ext {
	case "docx", "doc", "dot", "dotx", "odt", "ott", "rtf", "docm":
		return c.wordToPDF(inputPath, outputPath)
	case "xlsx", "xls", "xlsm", "xlsb", "csv", "ods", "ots":
		return c.excelToPDF(inputPath, outputPath)
	case "pptx", "ppt", "pps", "ppsx", "pptm", "odp", "otp":
		return c.powerpointToPDF(inputPath, outputPath)
	default:
		return fmt.Errorf("unsupported file type: %s", ext)
	}
}

// wordToPDF converts Word documents to PDF using COM automation
func (c *OfficeWin32Converter) wordToPDF(inputPath string, outputPath string) error {
	fmt.Printf("Converting Word document: %s -> %s\n", inputPath, outputPath)

	// Initialize Word on first use
	if c.wordApp == nil {
		// Initialize COM once for all Office apps
		if !c.comInitialized {
			runtime.LockOSThread()
			err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
			if err != nil {
				return fmt.Errorf("COM initialization failed: %w", err)
			}
			c.comInitialized = true
			fmt.Println("COM initialized for Office applications")
		}

		unknown, err := oleutil.CreateObject("Word.Application")
		if err != nil {
			return fmt.Errorf("failed to create Word.Application: %w", err)
		}

		c.wordApp, err = unknown.QueryInterface(ole.IID_IDispatch)
		unknown.Release()
		if err != nil {
			return fmt.Errorf("QueryInterface failed: %w", err)
		}

		oleutil.PutProperty(c.wordApp, "Visible", false)
		oleutil.PutProperty(c.wordApp, "DisplayAlerts", 0)

		c.wordDocs = oleutil.MustGetProperty(c.wordApp, "Documents").ToIDispatch()

		fmt.Println("Word application initialized (reusable)")
	}

	// Convert to absolute paths
	absInputPath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	absOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	fmt.Printf("Opening document: %s\n", absInputPath)

	// Open document
	// Parameters: FileName, ConfirmConversions, ReadOnly, AddToRecentFiles
	doc, err := oleutil.CallMethod(c.wordDocs, "Open", absInputPath, false, false, false)
	if err != nil {
		return fmt.Errorf("failed to open document: %w", err)
	}
	docDispatch := doc.ToIDispatch()
	defer docDispatch.Release()

	fmt.Println("Document opened, exporting to PDF...")

	// Export as PDF
	const wdFormatPDF = 17
	_, err = oleutil.CallMethod(docDispatch, "ExportAsFixedFormat", absOutputPath, wdFormatPDF, false)
	if err != nil {
		oleutil.CallMethod(docDispatch, "Close", false)
		return fmt.Errorf("failed to export as PDF: %w", err)
	}

	// Close document without saving
	oleutil.CallMethod(docDispatch, "Close", false)

	// Verify the PDF was created and has content
	if stat, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		return fmt.Errorf("PDF file was not created")
	} else if stat.Size() == 0 {
		return fmt.Errorf("PDF file is empty")
	} else {
		fmt.Printf("PDF created successfully: %d bytes\n", stat.Size())
	}

	return nil
}

// excelToPDF converts Excel spreadsheets to PDF using COM automation
func (c *OfficeWin32Converter) excelToPDF(inputPath string, outputPath string) error {
	fmt.Printf("Converting Excel document: %s -> %s\n", inputPath, outputPath)

	// Initialize Excel on first use
	if c.excelApp == nil {
		// Initialize COM once for all Office apps
		if !c.comInitialized {
			runtime.LockOSThread()
			err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
			if err != nil {
				return fmt.Errorf("COM initialization failed: %w", err)
			}
			c.comInitialized = true
			fmt.Println("COM initialized for Office applications")
		}

		unknown, err := oleutil.CreateObject("Excel.Application")
		if err != nil {
			return fmt.Errorf("failed to create Excel.Application: %w", err)
		}

		c.excelApp, err = unknown.QueryInterface(ole.IID_IDispatch)
		unknown.Release()
		if err != nil {
			return fmt.Errorf("QueryInterface failed: %w", err)
		}

		oleutil.PutProperty(c.excelApp, "Visible", false)
		oleutil.PutProperty(c.excelApp, "DisplayAlerts", false)

		c.excelWorkbooks = oleutil.MustGetProperty(c.excelApp, "Workbooks").ToIDispatch()

		fmt.Println("Excel application initialized (reusable)")
	}

	// Convert to absolute paths
	absInputPath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	absOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	fmt.Printf("Opening workbook: %s\n", absInputPath)

	// Open workbook
	wb, err := oleutil.CallMethod(c.excelWorkbooks, "Open", absInputPath)
	if err != nil {
		return fmt.Errorf("failed to open workbook: %w", err)
	}
	wbDispatch := wb.ToIDispatch()
	defer wbDispatch.Release()

	fmt.Println("Workbook opened, exporting to PDF...")

	// Export as PDF (xlTypePDF = 0)
	const xlTypePDF = 0
	_, err = oleutil.CallMethod(wbDispatch, "ExportAsFixedFormat", xlTypePDF, absOutputPath)
	if err != nil {
		oleutil.CallMethod(wbDispatch, "Close", false)
		return fmt.Errorf("failed to export as PDF: %w", err)
	}

	// Close workbook
	oleutil.CallMethod(wbDispatch, "Close", false)

	// Verify the PDF was created
	if stat, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		return fmt.Errorf("PDF file was not created")
	} else if stat.Size() == 0 {
		return fmt.Errorf("PDF file is empty")
	} else {
		fmt.Printf("PDF created successfully: %d bytes\n", stat.Size())
	}

	return nil
}

// powerpointToPDF converts PowerPoint presentations to PDF using COM automation
func (c *OfficeWin32Converter) powerpointToPDF(inputPath string, outputPath string) error {
	fmt.Printf("Converting PowerPoint presentation: %s -> %s\n", inputPath, outputPath)

	// Initialize PowerPoint on first use
	if c.pptApp == nil {
		// Initialize COM once for all Office apps
		if !c.comInitialized {
			runtime.LockOSThread()
			err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED|ole.COINIT_SPEED_OVER_MEMORY)
			if err != nil {
				return fmt.Errorf("COM initialization failed: %w", err)
			}
			c.comInitialized = true
			fmt.Println("COM initialized for Office applications")
		}

		unknown, err := oleutil.CreateObject("PowerPoint.Application")
		if err != nil {
			return fmt.Errorf("failed to create PowerPoint.Application: %w", err)
		}

		c.pptApp, err = unknown.QueryInterface(ole.IID_IDispatch)
		unknown.Release()
		if err != nil {
			return fmt.Errorf("QueryInterface failed: %w", err)
		}

		c.pptPresentations = oleutil.MustGetProperty(c.pptApp, "Presentations").ToIDispatch()

		fmt.Println("PowerPoint application initialized (reusable)")
	}

	// Convert to absolute paths
	absInputPath, err := filepath.Abs(inputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	absOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	fmt.Printf("Opening presentation: %s\n", absInputPath)

	// Open presentation
	// Parameters: FileName, ReadOnly (default -1), Untitled (default -1), WithWindow (0 = hidden)
	pres, err := oleutil.CallMethod(c.pptPresentations, "Open", absInputPath, int32(-1), int32(-1), int32(0))
	if err != nil {
		return fmt.Errorf("failed to open presentation: %w", err)
	}
	presDispatch := pres.ToIDispatch()
	defer presDispatch.Release()

	fmt.Println("Presentation opened, saving as PDF...")

	// Save as PDF using SaveAs method
	// ppSaveAsPDF = 32
	const ppSaveAsPDF = 32

	// Use SaveAs with proper parameters
	_, err = oleutil.CallMethod(presDispatch, "SaveAs", absOutputPath, int32(ppSaveAsPDF))
	if err != nil {
		oleutil.CallMethod(presDispatch, "Close")
		return fmt.Errorf("failed to save as PDF: %w", err)
	}

	// Close presentation
	oleutil.CallMethod(presDispatch, "Close")

	// Verify the PDF was created
	if stat, err := os.Stat(absOutputPath); os.IsNotExist(err) {
		return fmt.Errorf("PDF file was not created")
	} else if stat.Size() == 0 {
		return fmt.Errorf("PDF file is empty")
	} else {
		fmt.Printf("PDF created successfully: %d bytes\n", stat.Size())
	}

	return nil
}
