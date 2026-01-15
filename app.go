package main

import (
	"PrintReactor/internal/config"
	"PrintReactor/internal/converters"
	"PrintReactor/internal/dialogs"
	"PrintReactor/internal/printing"
	"PrintReactor/internal/queue"
	"context"
	"fmt"
)

// App struct
type App struct {
	ctx              context.Context
	queueService     *queue.Service
	printService     *printing.Service
	dialogHandler    *dialogs.Handler
	converterHandler *converters.Handler
	config           *config.Config
}

// NewApp creates a new App application struct
func NewApp(queueService *queue.Service) *App {
	printService := printing.NewService(queueService)
	dialogHandler := dialogs.NewHandler(queueService)

	return &App{
		queueService:  queueService,
		printService:  printService,
		dialogHandler: dialogHandler,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Set context for services that need it
	a.printService.SetContext(ctx)
	a.dialogHandler.SetContext(ctx)

	// Load configuration
	a.loadConfig()

	// Initialize converter handler and converters
	a.converterHandler = converters.NewHandler(a.config)
	a.converterHandler.SetContext(ctx)
	a.converterHandler.InitializeConverters()

	// Save config after initialization
	a.saveConfig()
}

// loadConfig loads the application configuration
func (a *App) loadConfig() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Warning: Failed to load config, using defaults: %v\n", err)
		cfg = config.DefaultConfig()
	}
	a.config = cfg
	fmt.Printf("Config loaded from: %s\n", getConfigPath())
}

// saveConfig saves the current configuration to disk
func (a *App) saveConfig() error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}

	err := config.Save(a.config)
	if err != nil {
		fmt.Printf("Failed to save config: %v\n", err)
		return err
	}

	fmt.Println("Config saved successfully")
	return nil
}

func getConfigPath() string {
	path, _ := config.GetConfigPath()
	return path
}

// domReady is called after front-end resources have been loaded
func (a *App) domReady(ctx context.Context) {
	// Add action here...
}

// beforeClose is called when the application is about to quit,
// either by clicking the window close button or calling runtime.Quit.
// Returning true will cause the application to continue, false will continue shutdown as normal.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	return false
}

// shutdown is called at application termination
func (a *App) shutdown(ctx context.Context) {
	// Perform teardown here...
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// Queue Operations

// AddToQueue adds files or folders to the print queue
// Handles recursive folder parsing automatically
func (a *App) AddToQueue(paths []string) ([]queue.FileItem, error) {
	return a.queueService.AddItems(paths)
}

// GetQueue returns all items in the print queue
func (a *App) GetQueue() []queue.FileItem {
	return a.queueService.GetItems()
}

// RemoveFromQueue removes items by their IDs
func (a *App) RemoveFromQueue(ids []string) error {
	return a.queueService.RemoveItems(ids)
}

// ClearQueue removes all items from the queue
func (a *App) ClearQueue() error {
	return a.queueService.ClearItems()
}

// ClearQueueByStatus removes all items with a specific status (e.g., "done")
func (a *App) ClearQueueByStatus(status string) error {
	return a.queueService.ClearByStatus(status)
}

// ResetQueueStatus resets items to pending status
// If ids is empty, resets all items
func (a *App) ResetQueueStatus(ids []string) error {
	return a.queueService.ResetStatus(ids)
}

// UpdateItemStatus updates the status of a specific queue item
func (a *App) UpdateItemStatus(id string, status string) error {
	return a.queueService.UpdateItemStatus(id, status)
}

// OpenFileDialog opens a native file picker dialog and adds selected files to the queue
func (a *App) OpenFileDialog() ([]queue.FileItem, error) {
	return a.dialogHandler.OpenFileDialog()
}

// OpenFolderDialog opens a native folder picker dialog and adds all supported files from the folder to the queue
func (a *App) OpenFolderDialog() ([]queue.FileItem, error) {
	return a.dialogHandler.OpenFolderDialog()
}

// StartPrinting starts printing all pending items in the queue
// itemIDs specifies the order in which items should be printed (from UI table)
func (a *App) StartPrinting(printerName string, itemIDs []string) error {
	return a.printService.Start(printerName, itemIDs)
}

// StopPrinting stops the current print job
func (a *App) StopPrinting() error {
	return a.printService.Stop()
}

// IsPrinting returns whether a print job is currently in progress
func (a *App) IsPrinting() bool {
	return a.printService.IsPrinting()
}

// Converter Management

// GetConverterInfo returns all available converters
func (a *App) GetConverterInfo() []converters.ConverterInfo {
	return a.converterHandler.GetConverterInfo()
}

// GetFileTypePreferences returns all file types with their converter preferences
func (a *App) GetFileTypePreferences() []converters.FileTypePreference {
	return a.converterHandler.GetFileTypePreferences()
}

// SetConverterPreference sets the preferred converter for a file type
func (a *App) SetConverterPreference(fileType string, converterName string) error {
	err := a.converterHandler.SetConverterPreference(fileType, converterName)
	if err != nil {
		return err
	}
	return a.saveConfig()
}

// ResetConverterPreference removes the preference for a file type (will use default)
func (a *App) ResetConverterPreference(fileType string) error {
	err := a.converterHandler.ResetConverterPreference(fileType)
	if err != nil {
		return err
	}
	return a.saveConfig()
}

// GetLanguage returns the current language setting
func (a *App) GetLanguage() string {
	if a.config == nil {
		return "en"
	}
	if a.config.AppSettings.Language == "" {
		return "en"
	}
	return a.config.AppSettings.Language
}

// SetLanguage sets the application language
func (a *App) SetLanguage(language string) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}

	// Validate language
	if language != "en" && language != "fr" {
		return fmt.Errorf("invalid language: %s (must be 'en' or 'fr')", language)
	}

	a.config.AppSettings.Language = language
	return a.saveConfig()
}

// GetTheme returns the current theme setting
func (a *App) GetTheme() string {
	if a.config == nil {
		return "system"
	}
	if a.config.AppSettings.Theme == "" {
		return "system"
	}
	return a.config.AppSettings.Theme
}

// SetTheme sets the application theme
func (a *App) SetTheme(theme string) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}

	// Validate theme
	if theme != "light" && theme != "dark" && theme != "system" {
		return fmt.Errorf("invalid theme: %s (must be 'light', 'dark', or 'system')", theme)
	}

	a.config.AppSettings.Theme = theme
	return a.saveConfig()
}
