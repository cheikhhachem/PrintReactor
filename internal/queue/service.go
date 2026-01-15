package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// FileItem represents a file in the print queue
type FileItem struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Path      string `json:"path"`
	Type      string `json:"type"`
	Status    string `json:"status"` // pending, printing, done, error
	Copies    int    `json:"copies"`
	PageRange string `json:"pageRange"`
	Size      string `json:"size"`
	EditDate  string `json:"editDate"`
}

// Service manages the print queue
type Service struct {
	mu    sync.RWMutex
	items []FileItem
}

// NewService creates a new queue service
func NewService() *Service {
	return &Service{
		items: []FileItem{},
	}
}

// Supported file extensions for printing
var supportedExtensions = map[string]bool{
	".pdf":   true,
	".docx":  true,
	".doc":   true,
	".dot":   true,
	".dotx":  true,
	".xlsx":  true,
	".xls":   true,
	".xlsm":  true,
	".xlsb":  true,
	".odt":   true,
	".ott":   true,
	".ods":   true,
	".ots":   true,
	".docm":  true,
	".pptx":  true,
	".ppt":   true,
	".pps":   true,
	".ppsx":  true,
	".pptm":  true,
	".odp":   true,
	".otp":   true,
	".txt":   true,
	".rtf":   true,
	".csv":   true,
	".log":   true,
	".md":    true,
	".json":  true,
	".xml":   true,
	".yaml":  true,
	".yml":   true,
	".ini":   true,
	".conf":  true,
	".cfg":   true,
	".html":  true,
	".htm":   true,
	".mht":   true,
	".mhtml": true,
	".jpg":   true,
	".jpeg":  true,
	".png":   true,
	".bmp":   true,
	".gif":   true,
	".tiff":  true,
	".tif":   true,
	".webp":  true,
}

// naturalSort compares two strings using natural/numeric ordering
// e.g., "file 9" comes before "file 12"
func naturalSort(a, b string) bool {
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	// Regular expression to split strings into text and number parts
	re := regexp.MustCompile(`(\d+|\D+)`)
	partsA := re.FindAllString(a, -1)
	partsB := re.FindAllString(b, -1)

	minLen := len(partsA)
	if len(partsB) < minLen {
		minLen = len(partsB)
	}

	for i := 0; i < minLen; i++ {
		partA := partsA[i]
		partB := partsB[i]

		// Check if both parts are numbers
		numA, errA := strconv.Atoi(partA)
		numB, errB := strconv.Atoi(partB)

		if errA == nil && errB == nil {
			// Both are numbers - compare numerically
			if numA != numB {
				return numA < numB
			}
		} else {
			// At least one is text - compare lexicographically
			if partA != partB {
				return partA < partB
			}
		}
	}

	// If all parts are equal so far, shorter string comes first
	return len(partsA) < len(partsB)
}

// AddItems adds files or folders to the queue
// Recursively parses folders and adds all supported files
func (s *Service) AddItems(paths []string) ([]FileItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var newItems []FileItem

	for _, path := range paths {
		items, err := s.processPath(path)
		if err != nil {
			// Log error but continue with other paths
			fmt.Printf("Error processing path %s: %v\n", path, err)
			continue
		}
		newItems = append(newItems, items...)
	}

	// Sort new items using natural/numeric sorting
	sort.Slice(newItems, func(i, j int) bool {
		return naturalSort(newItems[i].Filename, newItems[j].Filename)
	})

	s.items = append(s.items, newItems...)
	return newItems, nil
}

// processPath handles a single file or folder path
func (s *Service) processPath(path string) ([]FileItem, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("cannot access path: %w", err)
	}

	if info.IsDir() {
		return s.processFolder(path)
	}

	// Single file
	if s.isSupportedFile(path) {
		item, err := s.createFileItem(path, info)
		if err != nil {
			return nil, err
		}
		return []FileItem{item}, nil
	}

	return nil, fmt.Errorf("unsupported file type: %s", path)
}

// processFolder recursively processes a folder and all subfolders
func (s *Service) processFolder(folderPath string) ([]FileItem, error) {
	var items []FileItem

	err := filepath.WalkDir(folderPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			fmt.Printf("Error accessing %s: %v\n", path, err)
			return nil // Continue walking
		}

		// Skip directories
		if d.IsDir() {
			return nil
		}

		// Check if file is supported
		if !s.isSupportedFile(path) {
			return nil
		}

		// Get file info
		info, err := d.Info()
		if err != nil {
			fmt.Printf("Error getting info for %s: %v\n", path, err)
			return nil
		}

		// Create file item
		item, err := s.createFileItem(path, info)
		if err != nil {
			fmt.Printf("Error creating item for %s: %v\n", path, err)
			return nil
		}

		items = append(items, item)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error walking directory: %w", err)
	}

	return items, nil
}

// createFileItem creates a FileItem from file info
func (s *Service) createFileItem(path string, info os.FileInfo) (FileItem, error) {
	ext := strings.ToLower(filepath.Ext(path))
	filename := filepath.Base(path)

	// Format file size
	size := formatFileSize(info.Size())

	// Format date
	editDate := info.ModTime().Format("2006-01-02 15:04")

	item := FileItem{
		ID:        uuid.New().String(),
		Filename:  filename,
		Path:      path,
		Type:      strings.TrimPrefix(ext, "."),
		Status:    "pending",
		Copies:    1,
		PageRange: "All",
		Size:      size,
		EditDate:  editDate,
	}

	return item, nil
}

// isSupportedFile checks if a file extension is supported
func (s *Service) isSupportedFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return supportedExtensions[ext]
}

// formatFileSize formats bytes to human-readable size
func formatFileSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// GetItems returns all items in the queue
func (s *Service) GetItems() []FileItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Return a copy to prevent external modification
	items := make([]FileItem, len(s.items))
	copy(items, s.items)
	return items
}

// RemoveItems removes items by their IDs
func (s *Service) RemoveItems(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	var remaining []FileItem
	for _, item := range s.items {
		if !idMap[item.ID] {
			remaining = append(remaining, item)
		}
	}

	s.items = remaining
	return nil
}

// UpdateItemStatus updates the status of a specific item
func (s *Service) UpdateItemStatus(id string, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Status = status
			return nil
		}
	}

	return fmt.Errorf("item not found: %s", id)
}

// ClearItems removes all items from the queue
func (s *Service) ClearItems() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = []FileItem{}
	return nil
}

// ClearByStatus removes all items with a specific status
func (s *Service) ClearByStatus(status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var remaining []FileItem
	for _, item := range s.items {
		if item.Status != status {
			remaining = append(remaining, item)
		}
	}

	s.items = remaining
	return nil
}

// ResetStatus resets all items (or specific items) to pending
func (s *Service) ResetStatus(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(ids) == 0 {
		// Reset all items
		for i := range s.items {
			s.items[i].Status = "pending"
		}
		return nil
	}

	// Reset specific items
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	for i := range s.items {
		if idMap[s.items[i].ID] {
			s.items[i].Status = "pending"
		}
	}

	return nil
}

// GetItemByID returns a single item by ID
func (s *Service) GetItemByID(id string) (*FileItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, item := range s.items {
		if item.ID == id {
			itemCopy := item
			return &itemCopy, nil
		}
	}

	return nil, fmt.Errorf("item not found: %s", id)
}
