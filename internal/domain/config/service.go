package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bryan/stream-controller-x/internal/domain/primitives"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// ConfigService defines the core business operations for configuration management
type ConfigService interface {
	// Page Operations
	GetPage(pageID string) (*config.PageLayout, error)
	GetPages() ([]config.PageLayout, error)
	CreatePage(name, description string) (*config.PageLayout, error)
	UpdatePage(pageID string, page config.PageLayout) error
	DeletePage(pageID string) error

	// App Operations
	GetApp(appID string) (*config.AppConfig, error)
	GetApps() ([]config.AppConfig, error)
	CreateApp(name, detectWindow, activation string) (*config.AppConfig, error)
	UpdateApp(appID string, app config.AppConfig) error
	DeleteApp(appID string) error

	// Button Operations
	GetButton(pageID string, buttonIndex int) (*config.ButtonConfig, error)
	UpdateButton(pageID string, buttonIndex int, buttonConfig config.ButtonConfig) error
	DeleteButton(pageID string, buttonIndex int) error
	GetAppButton(appID string, buttonIndex int) (*config.ButtonConfig, error)
	UpdateAppButton(appID string, buttonIndex int, buttonConfig config.ButtonConfig) error
	DeleteAppButton(appID string, buttonIndex int) error

	// Validation
	ValidateButtonConfig(buttonConfig config.ButtonConfig) primitives.ValidationErrors
	ValidatePageConfig(page config.PageLayout) primitives.ValidationErrors
	ValidateAppConfig(app config.AppConfig) primitives.ValidationErrors

	// Persistence
	Save() error
	Reload() error
	GetConfigPath() string

	// Migration
	MigrateFromOldLocation(oldPath, newPath string) error
	HasOldConfig() (bool, string)

	// Device Integration
	GetDeviceConfig() *config.DeviceConfig
	UpdateDeviceConfig(deviceConfig config.DeviceConfig) error
}

// ConfigRepository defines the data access contract for configuration
type ConfigRepository interface {
	// Config CRUD
	Load(path string) (*config.Config, error)
	Save(cfg *config.Config, path string) error
	Exists(path string) bool

	// Migration
	Migrate(oldPath, newPath string) error

	// Validation
	Validate(cfg *config.Config) primitives.ValidationErrors
}

// IconService defines operations for icon management
type IconService interface {
	// Icon Discovery
	GetAvailableIcons() ([]IconInfo, error)
	SearchIcons(query string) ([]IconInfo, error)
	ValidateIcon(iconName string) bool

	// Icon Information
	GetIconInfo(iconName string) (*IconInfo, error)
	GetIconUnicode(iconName string) (string, error)
}

// IconInfo represents information about an available icon
type IconInfo struct {
	Name        string `json:"name"`
	Unicode     string `json:"unicode"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Tags        []string `json:"tags"`
}

// EditContext represents the context for editing operations
type EditContext struct {
	Type        string // "page" or "app"
	ID          string // Page name or app name
	PageIndex   int    // For pages
	AppIndex    int    // For apps
	ButtonIndex int    // Button being edited
}

// ConfigServiceImpl implements ConfigService
type ConfigServiceImpl struct {
	repository ConfigRepository
	iconService IconService
	eventBus   primitives.EventBus
	config     *config.Config
	configPath string
}

// NewConfigService creates a new configuration service
func NewConfigService(repository ConfigRepository, iconService IconService, eventBus primitives.EventBus, configPath string) *ConfigServiceImpl {
	return &ConfigServiceImpl{
		repository:  repository,
		iconService: iconService,
		eventBus:    eventBus,
		configPath:  configPath,
	}
}

// Initialize loads the configuration
func (s *ConfigServiceImpl) Initialize(ctx context.Context) error {
	// Try to load from new location first
	cfg, err := s.repository.Load(s.configPath)
	if err != nil {
		// Try migration from old location
		if hasOld, oldPath := s.HasOldConfig(); hasOld {
			if err := s.MigrateFromOldLocation(oldPath, s.configPath); err != nil {
				return primitives.NewDomainError("MIGRATION_FAILED", "failed to migrate configuration", err)
			}
			// Load migrated config
			cfg, err = s.repository.Load(s.configPath)
			if err != nil {
				return primitives.NewDomainError("CONFIG_LOAD_FAILED", "failed to load migrated configuration", err)
			}
		} else {
			// Create default configuration
			cfg = config.GetDefaultConfig()
			if err := s.repository.Save(cfg, s.configPath); err != nil {
				return primitives.NewDomainError("CONFIG_SAVE_FAILED", "failed to save default configuration", err)
			}
		}
	}

	s.config = cfg
	return nil
}

// =============================================================================
// PAGE OPERATIONS
// =============================================================================

func (s *ConfigServiceImpl) GetPage(pageID string) (*config.PageLayout, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}

	for i, page := range s.config.Pages {
		if page.Name == pageID {
			return &s.config.Pages[i], nil
		}
	}

	return nil, primitives.NewDomainError("PAGE_NOT_FOUND", "page not found", nil).
		WithDetail("pageID", pageID)
}

func (s *ConfigServiceImpl) GetPages() ([]config.PageLayout, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}
	return s.config.Pages, nil
}

func (s *ConfigServiceImpl) CreatePage(name, description string) (*config.PageLayout, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}

	// Validate name is unique
	if _, err := s.GetPage(name); err == nil {
		return nil, primitives.NewDomainError("PAGE_EXISTS", "page already exists", nil).
			WithDetail("name", name)
	}

	newPage := config.PageLayout{
		Name:        name,
		Description: description,
		Buttons:     make(map[int]config.ButtonConfig),
	}

	s.config.Pages = append(s.config.Pages, newPage)

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewPageCreatedEvent(newPage))
	}

	return &newPage, nil
}

func (s *ConfigServiceImpl) UpdatePage(pageID string, page config.PageLayout) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find the page
	for i := range s.config.Pages {
		if s.config.Pages[i].Name == pageID {
			s.config.Pages[i] = page
			return nil
		}
	}

	return primitives.NewDomainError("PAGE_NOT_FOUND", "page not found", nil).
		WithDetail("pageID", pageID)
}

func (s *ConfigServiceImpl) DeletePage(pageID string) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find and remove page
	for i, page := range s.config.Pages {
		if page.Name == pageID {
			s.config.Pages = append(s.config.Pages[:i], s.config.Pages[i+1:]...)
			return nil
		}
	}

	return primitives.NewDomainError("PAGE_NOT_FOUND", "page not found", nil).
		WithDetail("pageID", pageID)
}

// =============================================================================
// APP OPERATIONS
// =============================================================================

func (s *ConfigServiceImpl) GetApp(appID string) (*config.AppConfig, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}

	for i, app := range s.config.Apps {
		if app.Name == appID {
			return &s.config.Apps[i], nil
		}
	}

	return nil, primitives.NewDomainError("APP_NOT_FOUND", "app not found", nil).
		WithDetail("appID", appID)
}

func (s *ConfigServiceImpl) GetApps() ([]config.AppConfig, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}
	return s.config.Apps, nil
}

func (s *ConfigServiceImpl) CreateApp(name, detectWindow, activation string) (*config.AppConfig, error) {
	if s.config == nil {
		return nil, primitives.ErrConfigNotLoaded
	}

	// Validate name is unique
	if _, err := s.GetApp(name); err == nil {
		return nil, primitives.NewDomainError("APP_EXISTS", "app already exists", nil).
			WithDetail("name", name)
	}

	newApp := config.AppConfig{
		Name:         name,
		DetectWindow: detectWindow,
		Activation:   activation,
		Buttons:      make(map[int]config.ButtonConfig),
	}

	s.config.Apps = append(s.config.Apps, newApp)

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewAppCreatedEvent(newApp))
	}

	return &newApp, nil
}

func (s *ConfigServiceImpl) UpdateApp(appID string, app config.AppConfig) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find the app
	for i := range s.config.Apps {
		if s.config.Apps[i].Name == appID {
			s.config.Apps[i] = app
			return nil
		}
	}

	return primitives.NewDomainError("APP_NOT_FOUND", "app not found", nil).
		WithDetail("appID", appID)
}

func (s *ConfigServiceImpl) DeleteApp(appID string) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find and remove app
	for i, app := range s.config.Apps {
		if app.Name == appID {
			s.config.Apps = append(s.config.Apps[:i], s.config.Apps[i+1:]...)
			return nil
		}
	}

	return primitives.NewDomainError("APP_NOT_FOUND", "app not found", nil).
		WithDetail("appID", appID)
}

func (s *ConfigServiceImpl) GetAppButton(appID string, buttonIndex int) (*config.ButtonConfig, error) {
	app, err := s.GetApp(appID)
	if err != nil {
		return nil, err
	}

	if buttonConfig, exists := app.Buttons[buttonIndex]; exists {
		return &buttonConfig, nil
	}

	return nil, primitives.NewDomainError("BUTTON_NOT_FOUND", "button not found", nil).
		WithDetail("appID", appID).
		WithDetail("buttonIndex", buttonIndex)
}

func (s *ConfigServiceImpl) UpdateAppButton(appID string, buttonIndex int, buttonConfig config.ButtonConfig) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Validate button configuration
	if validationErrors := s.ValidateButtonConfig(buttonConfig); validationErrors.HasErrors() {
		return primitives.NewDomainError("VALIDATION_FAILED", "button configuration validation failed", validationErrors)
	}

	// Find the app
	var targetApp *config.AppConfig
	for i := range s.config.Apps {
		if s.config.Apps[i].Name == appID {
			targetApp = &s.config.Apps[i]
			break
		}
	}

	if targetApp == nil {
		return primitives.NewDomainError("APP_NOT_FOUND", "app not found", nil).
			WithDetail("appID", appID)
	}

	// Initialize buttons map if nil
	if targetApp.Buttons == nil {
		targetApp.Buttons = make(map[int]config.ButtonConfig)
	}

	// Update button
	targetApp.Buttons[buttonIndex] = buttonConfig

	return nil
}

func (s *ConfigServiceImpl) DeleteAppButton(appID string, buttonIndex int) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find the app
	var targetApp *config.AppConfig
	for i := range s.config.Apps {
		if s.config.Apps[i].Name == appID {
			targetApp = &s.config.Apps[i]
			break
		}
	}

	if targetApp == nil {
		return primitives.NewDomainError("APP_NOT_FOUND", "app not found", nil).
			WithDetail("appID", appID)
	}

	if targetApp.Buttons == nil {
		return nil // Button doesn't exist, nothing to delete
	}

	// Delete button
	delete(targetApp.Buttons, buttonIndex)
	return nil
}

func (s *ConfigServiceImpl) DeleteButton(pageID string, buttonIndex int) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Find the page
	var targetPage *config.PageLayout
	for i := range s.config.Pages {
		if s.config.Pages[i].Name == pageID {
			targetPage = &s.config.Pages[i]
			break
		}
	}

	if targetPage == nil {
		return primitives.NewDomainError("PAGE_NOT_FOUND", "page not found", nil).
			WithDetail("pageID", pageID)
	}

	if targetPage.Buttons == nil {
		return nil // Button doesn't exist, nothing to delete
	}

	// Delete button
	delete(targetPage.Buttons, buttonIndex)
	return nil
}

// =============================================================================
// BUTTON OPERATIONS
// =============================================================================

func (s *ConfigServiceImpl) GetButton(pageID string, buttonIndex int) (*config.ButtonConfig, error) {
	page, err := s.GetPage(pageID)
	if err != nil {
		return nil, err
	}

	if buttonConfig, exists := page.Buttons[buttonIndex]; exists {
		return &buttonConfig, nil
	}

	return nil, primitives.NewDomainError("BUTTON_NOT_FOUND", "button not found", nil).
		WithDetail("pageID", pageID).
		WithDetail("buttonIndex", buttonIndex)
}

func (s *ConfigServiceImpl) UpdateButton(pageID string, buttonIndex int, buttonConfig config.ButtonConfig) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	// Validate button configuration
	if validationErrors := s.ValidateButtonConfig(buttonConfig); validationErrors.HasErrors() {
		return primitives.NewDomainError("VALIDATION_FAILED", "button configuration validation failed", validationErrors)
	}

	// Find the page
	var targetPage *config.PageLayout
	for i := range s.config.Pages {
		if s.config.Pages[i].Name == pageID {
			targetPage = &s.config.Pages[i]
			break
		}
	}

	if targetPage == nil {
		return primitives.NewDomainError("PAGE_NOT_FOUND", "page not found", nil).
			WithDetail("pageID", pageID)
	}

	// Get old config for event
	var oldConfig *config.ButtonConfig
	if existing, exists := targetPage.Buttons[buttonIndex]; exists {
		oldConfig = &existing
	}

	// Initialize buttons map if nil
	if targetPage.Buttons == nil {
		targetPage.Buttons = make(map[int]config.ButtonConfig)
	}

	// Update button
	targetPage.Buttons[buttonIndex] = buttonConfig

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewButtonConfiguredEvent(pageID, buttonIndex, oldConfig, buttonConfig))
	}

	return nil
}

// =============================================================================
// VALIDATION
// =============================================================================

func (s *ConfigServiceImpl) ValidateButtonConfig(buttonConfig config.ButtonConfig) primitives.ValidationErrors {
	var errors primitives.ValidationErrors

	// Required fields
	if buttonConfig.Type == "" {
		errors.Add("type", "required", "button type is required", buttonConfig.Type)
	}

	if buttonConfig.Label == "" {
		errors.Add("label", "required", "button label is required", buttonConfig.Label)
	}

	// Type-specific validation
	switch buttonConfig.Type {
	case "command":
		if buttonConfig.Command == "" {
			errors.Add("command", "required", "command is required for command type", buttonConfig.Command)
		}
	case "keyboard":
		if buttonConfig.Keys == "" {
			errors.Add("keys", "required", "keys are required for keyboard type", buttonConfig.Keys)
		}
	case "url":
		if buttonConfig.URL == "" {
			errors.Add("url", "required", "URL is required for URL type", buttonConfig.URL)
		}
	case "page_nav":
		if buttonConfig.PageAction == "" {
			errors.Add("page_action", "required", "page action is required for page navigation", buttonConfig.PageAction)
		}
	}

	// Icon validation
	if buttonConfig.Icon != "" && s.iconService != nil {
		if !s.iconService.ValidateIcon(buttonConfig.Icon) {
			errors.Add("icon", "invalid", "icon not found", buttonConfig.Icon)
		}
	}

	return errors
}

func (s *ConfigServiceImpl) ValidatePageConfig(page config.PageLayout) primitives.ValidationErrors {
	var errors primitives.ValidationErrors

	if page.Name == "" {
		errors.Add("name", "required", "page name is required", page.Name)
	}

	// Validate buttons
	for buttonIndex, button := range page.Buttons {
		buttonErrors := s.ValidateButtonConfig(button)
		for _, err := range buttonErrors {
			err.Field = fmt.Sprintf("buttons[%d].%s", buttonIndex, err.Field)
			errors = append(errors, err)
		}
	}

	return errors
}

func (s *ConfigServiceImpl) ValidateAppConfig(app config.AppConfig) primitives.ValidationErrors {
	var errors primitives.ValidationErrors

	if app.Name == "" {
		errors.Add("name", "required", "app name is required", app.Name)
	}

	if app.DetectWindow == "" {
		errors.Add("detect_window", "required", "detect window is required", app.DetectWindow)
	}

	// Validate buttons
	for buttonIndex, button := range app.Buttons {
		buttonErrors := s.ValidateButtonConfig(button)
		for _, err := range buttonErrors {
			err.Field = fmt.Sprintf("buttons[%d].%s", buttonIndex, err.Field)
			errors = append(errors, err)
		}
	}

	return errors
}

// =============================================================================
// PERSISTENCE
// =============================================================================

func (s *ConfigServiceImpl) Save() error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}

	err := s.repository.Save(s.config, s.configPath)

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewConfigSavedEvent(s.configPath, err == nil, err))
	}

	if err != nil {
		return primitives.NewDomainError("CONFIG_SAVE_FAILED", "failed to save configuration", err)
	}

	return nil
}

func (s *ConfigServiceImpl) GetConfigPath() string {
	return s.configPath
}

func (s *ConfigServiceImpl) Reload() error {
	cfg, err := s.repository.Load(s.configPath)
	if err != nil {
		return primitives.NewDomainError("CONFIG_LOAD_FAILED", "failed to reload configuration", err)
	}
	s.config = cfg
	return nil
}

func (s *ConfigServiceImpl) GetDeviceConfig() *config.DeviceConfig {
	if s.config == nil {
		return nil
	}
	return &s.config.Device
}

func (s *ConfigServiceImpl) UpdateDeviceConfig(deviceConfig config.DeviceConfig) error {
	if s.config == nil {
		return primitives.ErrConfigNotLoaded
	}
	s.config.Device = deviceConfig
	return nil
}

// =============================================================================
// MIGRATION
// =============================================================================

func (s *ConfigServiceImpl) MigrateFromOldLocation(oldPath, newPath string) error {
	err := s.repository.Migrate(oldPath, newPath)

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewConfigMigratedEvent(oldPath, newPath))
	}

	if err != nil {
		return primitives.NewDomainError("MIGRATION_FAILED", "failed to migrate configuration", err)
	}

	return nil
}

func (s *ConfigServiceImpl) HasOldConfig() (bool, string) {
	// Check for old razer-stream-deck config
	oldPath := getOldConfigPath()
	return s.repository.Exists(oldPath), oldPath
}

func getOldConfigPath() string {
	// This matches the old location from the original code
	home := os.Getenv("HOME")
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "razer-stream-deck", "config.yaml")
}