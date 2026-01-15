package printer

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Service handles printer operations
type Service struct{}

// NewService creates a new printer service
func NewService() *Service {
	return &Service{}
}

type PrinterSize struct {
	Width  uint32
	Height uint32
}

type PrinterRect struct {
	Left   uint32
	Top    uint32
	Right  uint32
	Bottom uint32
}

type PrinterFormInfo struct {
	Flags         uint32
	Name          string
	Size          PrinterSize
	ImageableArea PrinterRect
}

type PrinterJobInfo struct {
	JobID           uint32
	UserMachineName string
	UserName        string
	DocumentName    string
	DataType        string
	Status          string
	StatusCode      uint32
	Priority        uint32
	Position        uint32
	TotalPages      uint32
	PagesPrinted    uint32
	Submitted       string // ISO8601 string
}

// ReadPrinterNames returns all printer names on the system
func (s *Service) ReadPrinterNames() ([]string, error) {
	return readPrinterNamesPlatform()
}

// GetDefaultPrinter returns the default printer name
func (s *Service) GetDefaultPrinter() (string, error) {
	return getDefaultPrinterPlatform()
}

// SetDefaultPrinter sets the default printer
func (s *Service) SetDefaultPrinter(printerName string) error {
	return setDefaultPrinterPlatform(printerName)
}

// GetPrinterForms returns all paper size forms for a specific printer
func (s *Service) GetPrinterForms(printerName string) ([]PrinterFormInfo, error) {
	return getPrinterFormsPlatform(printerName)
}

// GetPrinterJobs returns all print jobs for a specific printer
func (s *Service) GetPrinterJobs(printerName string) ([]PrinterJobInfo, error) {
	return getPrinterJobsPlatform(printerName)
}

// AddCustomPaperSize adds a custom paper size to the print server
func (s *Service) AddCustomPaperSize(printerName, paperName string, widthMM, heightMM, leftMM, topMM uint32) error {
	return addCustomPaperSizePlatform(printerName, paperName, widthMM, heightMM, leftMM, topMM)
}

// OpenPrinterPreferences opens the OS-specific printer settings dialog
func (s *Service) OpenPrinterPreferences(printerName string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// /e = Open Printing Preferences
		// /n = Name of the printer
		cmd = exec.Command("rundll32.exe", "printui.dll,PrintUIEntry", "/e", "/n", printerName)

	case "linux":
		// system-config-printer is the standard GUI for CUPS on most distros
		cmd = exec.Command("system-config-printer", "--show-properties", printerName)

	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return cmd.Start()
}
