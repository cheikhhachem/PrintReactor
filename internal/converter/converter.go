package converter

import (
	"PrintReactor/internal/config"
	"fmt"
	"sync"
)

// Converter interface defines methods for converting files to PDF
type Converter interface {
	// Name returns the converter name (e.g., "office_win32", "libreoffice")
	Name() string

	// DisplayName returns a user-friendly name
	DisplayName() string

	// SupportedTypes returns file extensions this converter can handle (without dot)
	SupportedTypes() []string

	// Available checks if this converter is available on the system
	Available() bool

	// ConvertToPDF converts a file to PDF
	// inputPath: source file path
	// outputPath: destination PDF path
	ConvertToPDF(inputPath string, outputPath string) error
}

// ConverterRegistry manages available converters and user preferences
type ConverterRegistry struct {
	mu          sync.RWMutex
	converters  map[string]Converter // name -> converter
	preferences map[string]string    // fileType -> converterName (user preferences)
}

var globalRegistry *ConverterRegistry
var once sync.Once

// GetRegistry returns the global converter registry (singleton)
func GetRegistry() *ConverterRegistry {
	once.Do(func() {
		globalRegistry = &ConverterRegistry{
			converters:  make(map[string]Converter),
			preferences: make(map[string]string),
		}
	})
	return globalRegistry
}

// Register adds a converter to the registry
func (r *ConverterRegistry) Register(converter Converter) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.converters[converter.Name()] = converter
}

// GetConverter retrieves a converter by name
func (r *ConverterRegistry) GetConverter(name string) (Converter, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	conv, ok := r.converters[name]
	return conv, ok
}

// GetAvailableConverters returns all registered and available converters
func (r *ConverterRegistry) GetAvailableConverters() []Converter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	available := []Converter{}
	for _, conv := range r.converters {
		if conv.Available() {
			available = append(available, conv)
		}
	}
	return available
}

// CleanupAll calls cleanup on converters that support it
func (r *ConverterRegistry) CleanupAll() {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, conv := range r.converters {
		// Check if converter has Cleanup method (type assertion)
		if cleanable, ok := conv.(interface{ Cleanup() }); ok {
			cleanable.Cleanup()
		}
	}
}

// GetConverterForType returns the best converter for a file type
// Priority: user preference > first available converter > error
func (r *ConverterRegistry) GetConverterForType(fileType string) (Converter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Check user preference
	if preferredName, ok := r.preferences[fileType]; ok {
		if conv, exists := r.converters[preferredName]; exists && conv.Available() {
			// Check if it actually supports this type
			for _, t := range conv.SupportedTypes() {
				if t == fileType {
					return conv, nil
				}
			}
		}
	}

	// Find first available converter that supports this type
	for _, conv := range r.converters {
		if !conv.Available() {
			continue
		}
		for _, t := range conv.SupportedTypes() {
			if t == fileType {
				return conv, nil
			}
		}
	}

	return nil, fmt.Errorf("no available converter for file type: %s", fileType)
}

// SetPreference sets the preferred converter for a file type
func (r *ConverterRegistry) SetPreference(fileType string, converterName string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify converter exists and supports the type
	conv, exists := r.converters[converterName]
	if !exists {
		return fmt.Errorf("converter not found: %s", converterName)
	}

	supported := false
	for _, t := range conv.SupportedTypes() {
		if t == fileType {
			supported = true
			break
		}
	}

	if !supported {
		return fmt.Errorf("converter %s does not support file type: %s", converterName, fileType)
	}

	r.preferences[fileType] = converterName
	return nil
}

// GetPreference returns the preferred converter name for a file type
func (r *ConverterRegistry) GetPreference(fileType string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	name, ok := r.preferences[fileType]
	return name, ok
}

// CanConvert checks if any available converter can handle this file type
func (r *ConverterRegistry) CanConvert(fileType string) bool {
	_, err := r.GetConverterForType(fileType)
	return err == nil
}

// GetSupportedTypes returns all file types that can be converted
func (r *ConverterRegistry) GetSupportedTypes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	typesMap := make(map[string]bool)
	for _, conv := range r.converters {
		if !conv.Available() {
			continue
		}
		for _, t := range conv.SupportedTypes() {
			typesMap[t] = true
		}
	}

	types := []string{}
	for t := range typesMap {
		types = append(types, t)
	}
	return types
}

// LoadPreferences loads converter preferences from config
func (r *ConverterRegistry) LoadPreferences(cfg *config.Config) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for fileType, converterName := range cfg.ConverterPreferences {
		r.preferences[fileType] = converterName
	}
}

// SavePreferences saves current preferences to config
func (r *ConverterRegistry) SavePreferences(cfg *config.Config) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Clear existing preferences
	cfg.ConverterPreferences = make(map[string]string)

	// Copy current preferences
	for fileType, converterName := range r.preferences {
		cfg.ConverterPreferences[fileType] = converterName
	}
}

// SetDefaultPreferences sets default converter for all supported types if not already set
func (r *ConverterRegistry) SetDefaultPreferences(defaultConverterName string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Get the default converter
	defaultConv, exists := r.converters[defaultConverterName]
	if !exists || !defaultConv.Available() {
		return
	}

	// Set as default for all its supported types that don't have a preference
	for _, fileType := range defaultConv.SupportedTypes() {
		if _, hasPreference := r.preferences[fileType]; !hasPreference {
			r.preferences[fileType] = defaultConverterName
		}
	}
}
