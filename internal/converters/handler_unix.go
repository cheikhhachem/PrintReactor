//go:build !windows

package converters

import (
	"PrintReactor/internal/converter"
)

// registerPlatformConverters registers platform-specific converters
// On Unix platforms (Linux/macOS), we register LibreOffice and OnlyOffice
func registerPlatformConverters(reg *converter.ConverterRegistry) {
	// Register LibreOffice converter
	libreOfficeConverter := converter.NewLibreOfficeConverter()
	reg.Register(libreOfficeConverter)

}

// setDefaultConverterPreferences sets platform-specific default preferences
func setDefaultConverterPreferences(reg *converter.ConverterRegistry) {
	// Try to set LibreOffice as default for office documents if available
	reg.SetDefaultPreferences("libreoffice")

	// Set defaults for other document types
	reg.SetDefaultPreferences("text")  // Text files
	reg.SetDefaultPreferences("image") // Image files
}
