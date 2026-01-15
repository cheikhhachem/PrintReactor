//go:build windows

package converters

import (
	"PrintReactor/internal/converter"
)

// registerPlatformConverters registers Windows-specific converters
func registerPlatformConverters(reg *converter.ConverterRegistry) {
	// Register LibreOffice converter (cross-platform, available on Windows too)
	libreOfficeConverter := converter.NewLibreOfficeConverter()
	reg.Register(libreOfficeConverter)

	// Register Win32 Office converter (Windows only)
	officeConverter := converter.NewOfficeWin32Converter()
	reg.Register(officeConverter)

}

// setDefaultConverterPreferences sets platform-specific default preferences
func setDefaultConverterPreferences(reg *converter.ConverterRegistry) {
	// Priority on Windows: LibreOffice> Microsoft Office
	reg.SetDefaultPreferences("libreoffice")  // LibreOffice (if available)
	reg.SetDefaultPreferences("office_win32") // Microsoft Office documents (if available)
	reg.SetDefaultPreferences("text")         // Text files
	reg.SetDefaultPreferences("image")        // Image files
}
