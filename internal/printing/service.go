package printing

import (
	"PrintReactor/internal/converter"
	"PrintReactor/internal/printer"
	"PrintReactor/internal/queue"
	"context"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Service handles print job execution
type Service struct {
	ctx          context.Context
	queueService *queue.Service
	mu           sync.RWMutex
	isPrinting   bool
	stopPrinting bool
}

// NewService creates a new printing service
func NewService(queueService *queue.Service) *Service {
	s := &Service{
		queueService: queueService,
		isPrinting:   false,
		stopPrinting: false,
	}
	
	// Start background cleanup routine for old temp files
	go s.periodicCleanup()
	
	return s
}

// periodicCleanup runs in background to remove old temp files
func (s *Service) periodicCleanup() {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	
	// Do initial cleanup
	s.CleanupOldTempFiles(1 * time.Hour)
	
	for range ticker.C {
		// Clean up files older than 1 hour
		s.CleanupOldTempFiles(1 * time.Hour)
	}
}

// SetContext sets the Wails runtime context
func (s *Service) SetContext(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ctx = ctx
}

// Start begins printing all pending items in the queue
// itemIDs specifies the order in which items should be printed (from UI table)
func (s *Service) Start(printerName string, itemIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.isPrinting {
		return fmt.Errorf("printing already in progress")
	}

	if printerName == "" {
		return fmt.Errorf("printer name is required")
	}

	// Start printing in a goroutine
	go s.processQueue(printerName, itemIDs)

	return nil
}

// Stop stops the current print job
func (s *Service) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isPrinting {
		return fmt.Errorf("no print job in progress")
	}

	s.stopPrinting = true
	return nil
}

// IsPrinting returns whether a print job is currently in progress
func (s *Service) IsPrinting() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isPrinting
}

// processQueue processes items in the order specified by itemIDs (from UI table)
func (s *Service) processQueue(printerName string, itemIDs []string) {
	s.mu.Lock()
	s.isPrinting = true
	s.stopPrinting = false
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.isPrinting = false
		s.stopPrinting = false
		s.mu.Unlock()
	}()

	// Get all items from queue
	allItems := s.queueService.GetItems()

	// Create a map for quick lookup
	itemMap := make(map[string]queue.FileItem)
	for _, item := range allItems {
		itemMap[item.ID] = item
	}

	// Track time for throttling UI updates
	lastEventTime := time.Time{}
	eventThrottle := 200 * time.Millisecond

	// Process items in the order specified by itemIDs
	for _, itemID := range itemIDs {
		item, exists := itemMap[itemID]
		if !exists {
			continue
		}
		// Check if we should stop
		s.mu.RLock()
		shouldStop := s.stopPrinting
		s.mu.RUnlock()

		if shouldStop {
			break
		}

		// Skip non-pending items
		if item.Status != "pending" {
			continue
		}

		// Update status to printing
		err := s.queueService.UpdateItemStatus(item.ID, "printing")
		if err != nil {
			fmt.Printf("Error updating status: %v\n", err)
		}

		// Throttle UI update events - only emit if enough time has passed
		now := time.Now()
		if s.ctx != nil && now.Sub(lastEventTime) >= eventThrottle {
			runtime.EventsEmit(s.ctx, "queue:updated")
			lastEventTime = now
		}

		// Process the item
		err = s.processItem(item, printerName)
		if err != nil {
			fmt.Printf("Error processing %s: %v\n", item.Filename, err)
			s.queueService.UpdateItemStatus(item.ID, "error")
		} else {
			fmt.Printf("Successfully printed: %s\n", item.Filename)
			s.queueService.UpdateItemStatus(item.ID, "done")
		}

		// Throttle UI update events
		now = time.Now()
		if s.ctx != nil && now.Sub(lastEventTime) >= eventThrottle {
			runtime.EventsEmit(s.ctx, "queue:updated")
			lastEventTime = now
		}

		// Small delay between prints to avoid overwhelming the printer
		time.Sleep(500 * time.Millisecond)
	}

	// Final update to ensure UI reflects completed state
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "queue:updated")
	}

	// Emit completion event
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "print:completed")
	}

	// Cleanup converters (close Word, etc.)
	reg := converter.GetRegistry()
	reg.CleanupAll()

	fmt.Println("Print queue completed")
}

// processItem handles printing a single item (with conversion if needed)
func (s *Service) processItem(item queue.FileItem, printerName string) error {
	// If it's already a PDF, print directly
	if item.Type == "pdf" {
		fmt.Printf("Printing PDF: %s to %s\n", item.Filename, printerName)
		return printer.PrintPDF(item.Path, printerName)
	}

	// Need to convert to PDF first
	reg := converter.GetRegistry()
	if !reg.CanConvert(item.Type) {
		return fmt.Errorf("unsupported file type: %s", item.Type)
	}

	fmt.Printf("Converting %s to PDF...\n", item.Filename)

	// Create temp PDF in PrintReactor temp directory
	pdfPath, err := s.createTempPDF(item.Path)
	if err != nil {
		return fmt.Errorf("failed to create temp path: %w", err)
	}

	fmt.Printf("Temp PDF path: %s\n", pdfPath)

	// Get converter and convert
	conv, err := reg.GetConverterForType(item.Type)
	if err != nil {
		return fmt.Errorf("failed to get converter: %w", err)
	}

	fmt.Printf("Using converter: %s\n", conv.DisplayName())

	err = conv.ConvertToPDF(item.Path, pdfPath)
	if err != nil {
		return fmt.Errorf("conversion failed: %w", err)
	}

	fmt.Printf("Conversion successful, printing PDF...\n")

	// Print the converted PDF
	err = printer.PrintPDF(pdfPath, printerName)

	if err != nil {
		// Clean up immediately on failure
		os.Remove(pdfPath)
		return fmt.Errorf("failed to print converted PDF: %w", err)
	}

	// Schedule cleanup after a delay to allow print job to spool
	go s.delayedCleanup(pdfPath)

	return nil
}

// getTempDir returns the PrintReactor temp directory, creating it if needed
func (s *Service) getTempDir() (string, error) {
	var baseTemp string
	switch goruntime.GOOS {
	case "windows":
		baseTemp = os.Getenv("TEMP")
		if baseTemp == "" {
			baseTemp = os.Getenv("TMP")
		}
		if baseTemp == "" {
			baseTemp = os.TempDir()
		}
	case "darwin", "linux":
		baseTemp = os.TempDir()
	default:
		baseTemp = os.TempDir()
	}

	// Create PrintReactor subdirectory
	printReactorTemp := filepath.Join(baseTemp, "PrintReactor")
	err := os.MkdirAll(printReactorTemp, 0755)
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	return printReactorTemp, nil
}

// createTempPDF creates a unique temp PDF path based on the input file
func (s *Service) createTempPDF(inputPath string) (string, error) {
	tempDir, err := s.getTempDir()
	if err != nil {
		return "", err
	}

	// Create unique filename with timestamp
	baseName := filepath.Base(inputPath)
	baseName = baseName[:len(baseName)-len(filepath.Ext(baseName))]
	timestamp := time.Now().Format("20060102-150405")
	pdfFilename := fmt.Sprintf("%s-%s.pdf", baseName, timestamp)

	return filepath.Join(tempDir, pdfFilename), nil
}

// delayedCleanup removes a temp file after a delay to allow print spooling
func (s *Service) delayedCleanup(filePath string) {
	// Wait for print job to be spooled (typical spooling time)
	// Most print jobs spool within 5-10 seconds
	time.Sleep(15 * time.Second)

	err := os.Remove(filePath)
	if err != nil && !os.IsNotExist(err) {
		fmt.Printf("Warning: failed to cleanup temp file %s: %v\n", filePath, err)
	}
}

// CleanupOldTempFiles removes temp files older than specified duration
func (s *Service) CleanupOldTempFiles(olderThan time.Duration) error {
	tempDir, err := s.getTempDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(tempDir)
	if err != nil {
		return fmt.Errorf("failed to read temp directory: %w", err)
	}

	now := time.Now()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(tempDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		age := now.Sub(info.ModTime())
		if age > olderThan {
			err = os.Remove(filePath)
			if err != nil && !os.IsNotExist(err) {
				fmt.Printf("Warning: failed to cleanup old temp file %s: %v\n", filePath, err)
			}
		}
	}

	return nil
}
