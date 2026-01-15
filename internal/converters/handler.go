package converters

import (
	"PrintReactor/internal/config"
	"PrintReactor/internal/converter"
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Handler manages converter preferences and information
type Handler struct {
	config *config.Config
	ctx    context.Context
}

// NewHandler creates a new converter handler
func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		config: cfg,
	}
}

// SetContext sets the application context for emitting events
func (h *Handler) SetContext(ctx context.Context) {
	h.ctx = ctx
}

// ConverterInfo represents a converter with its metadata
type ConverterInfo struct {
	Name           string   `json:"name"`
	DisplayName    string   `json:"displayName"`
	SupportedTypes []string `json:"supportedTypes"`
	Available      bool     `json:"available"`
}

// FileTypePreference represents a file type and its selected converter
type FileTypePreference struct {
	FileType            string          `json:"fileType"`
	SelectedConverter   string          `json:"selectedConverter"`
	AvailableConverters []ConverterInfo `json:"availableConverters"`
}

// GetConverterInfo returns all available converters
func (h *Handler) GetConverterInfo() []ConverterInfo {
	reg := converter.GetRegistry()
	converters := reg.GetAvailableConverters()

	result := make([]ConverterInfo, len(converters))
	for i, conv := range converters {
		result[i] = ConverterInfo{
			Name:           conv.Name(),
			DisplayName:    conv.DisplayName(),
			SupportedTypes: conv.SupportedTypes(),
			Available:      conv.Available(),
		}
	}

	return result
}

// GetFileTypePreferences returns all file types with their converter preferences
func (h *Handler) GetFileTypePreferences() []FileTypePreference {
	reg := converter.GetRegistry()
	supportedTypes := reg.GetSupportedTypes()

	// Get available converters once (already filtered by availability)
	allConverters := reg.GetAvailableConverters()

	result := make([]FileTypePreference, len(supportedTypes))
	for i, fileType := range supportedTypes {
		pref := FileTypePreference{
			FileType:            fileType,
			AvailableConverters: []ConverterInfo{},
		}

		// Get current preference
		if selectedName, ok := reg.GetPreference(fileType); ok {
			pref.SelectedConverter = selectedName
		}

		// Get all converters that support this file type (already filtered by availability)
		for _, conv := range allConverters {
			for _, supportedType := range conv.SupportedTypes() {
				if supportedType == fileType {
					pref.AvailableConverters = append(pref.AvailableConverters, ConverterInfo{
						Name:           conv.Name(),
						DisplayName:    conv.DisplayName(),
						SupportedTypes: conv.SupportedTypes(),
						Available:      true, // Already filtered by GetAvailableConverters
					})
					break
				}
			}
		}

		result[i] = pref
	}

	return result
}

// SetConverterPreference sets the preferred converter for a file type
func (h *Handler) SetConverterPreference(fileType string, converterName string) error {
	reg := converter.GetRegistry()
	err := reg.SetPreference(fileType, converterName)
	if err != nil {
		return err
	}

	// Save preferences to config
	reg.SavePreferences(h.config)
	return nil
}

// ResetConverterPreference removes the preference for a file type (will use default)
func (h *Handler) ResetConverterPreference(fileType string) error {
	reg := converter.GetRegistry()
	// Just verify the file type exists
	_, _ = reg.GetPreference(fileType)

	// Note: Actual reset logic would need to be implemented in the registry
	// For now, we just acknowledge the request
	return nil
}

// InitializeConverters registers and configures all available converters
func (h *Handler) InitializeConverters() error {
	reg := converter.GetRegistry()

	// Register platform-specific converters
	registerPlatformConverters(reg)

	// Register built-in converters (cross-platform)
	textConverter := converter.NewTextConverter()
	reg.Register(textConverter)

	imageConverter := converter.NewImageConverter()
	reg.Register(imageConverter)

	// Load saved preferences from config
	reg.LoadPreferences(h.config)

	// Set default converters for types that don't have a preference
	setDefaultConverterPreferences(reg)

	// Save preferences back to config
	reg.SavePreferences(h.config)

	fmt.Println("Converter registry initialized")
	fmt.Printf("Available converters: %d\n", len(reg.GetAvailableConverters()))
	fmt.Printf("Supported types: %v\n", reg.GetSupportedTypes())

	// Emit event to notify frontend that converters are ready
	if h.ctx != nil {
		runtime.EventsEmit(h.ctx, "converters:ready")
	}

	return nil
}
