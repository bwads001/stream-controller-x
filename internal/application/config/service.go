package config

import (
	"context"
	"fmt"

	"github.com/bryan/stream-controller-x/internal/application/commands"
	domainconfig "github.com/bryan/stream-controller-x/internal/domain/config"
	pkgconfig "github.com/bryan/stream-controller-x/pkg/config"
)

// ConfigurationApp provides high-level configuration operations for the TUI
type ConfigurationApp interface {
	// Initialization
	Initialize(ctx context.Context) error

	// Page Operations
	GetPages() ([]pkgconfig.PageLayout, error)
	GetPage(pageID string) (*pkgconfig.PageLayout, error)
	CreatePage(name, description string) (*pkgconfig.PageLayout, error)

	// App Operations
	GetApps() ([]pkgconfig.AppConfig, error)
	GetApp(appID string) (*pkgconfig.AppConfig, error)

	// Button Operations
	EditButton(pageID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error
	EditAppButton(appID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error
	GetButton(pageID string, buttonIndex int) (*pkgconfig.ButtonConfig, error)
	DeleteButton(pageID string, buttonIndex int) error

	// Icon Operations
	GetAvailableIcons() ([]domainconfig.IconInfo, error)
	SearchIcons(query string) ([]domainconfig.IconInfo, error)
	ValidateIcon(iconName string) bool

	// Configuration Management
	Save() error
	GetConfigPath() string

	// Migration
	MigrateFromOldLocation() error
	HasOldConfig() bool
}

// ConfigurationAppImpl implements ConfigurationApp
type ConfigurationAppImpl struct {
	configService domainconfig.ConfigService
	commandExecutor *commands.CommandExecutor
}

// NewConfigurationApp creates a new configuration application service
func NewConfigurationApp(configService domainconfig.ConfigService, commandExecutor *commands.CommandExecutor) *ConfigurationAppImpl {
	return &ConfigurationAppImpl{
		configService:   configService,
		commandExecutor: commandExecutor,
	}
}

// Initialize initializes the configuration service
func (a *ConfigurationAppImpl) Initialize(ctx context.Context) error {
	if initializer, ok := a.configService.(*domainconfig.ConfigServiceImpl); ok {
		return initializer.Initialize(ctx)
	}
	return fmt.Errorf("config service does not support initialization")
}

// =============================================================================
// PAGE OPERATIONS
// =============================================================================

// GetPages returns all configured pages
func (a *ConfigurationAppImpl) GetPages() ([]pkgconfig.PageLayout, error) {
	return a.configService.GetPages()
}

// GetPage returns a specific page
func (a *ConfigurationAppImpl) GetPage(pageID string) (*pkgconfig.PageLayout, error) {
	return a.configService.GetPage(pageID)
}

// CreatePage creates a new page
func (a *ConfigurationAppImpl) CreatePage(name, description string) (*pkgconfig.PageLayout, error) {
	cmd := NewCreatePageCommand(a.configService, name, description)

	result := a.commandExecutor.Execute(context.Background(), cmd)
	if !result.Success {
		return nil, result.Error
	}

	// Return the created page
	return result.Data.(*pkgconfig.PageLayout), nil
}

// =============================================================================
// APP OPERATIONS
// =============================================================================

// GetApps returns all configured apps
func (a *ConfigurationAppImpl) GetApps() ([]pkgconfig.AppConfig, error) {
	return a.configService.GetApps()
}

// GetApp returns a specific app
func (a *ConfigurationAppImpl) GetApp(appID string) (*pkgconfig.AppConfig, error) {
	return a.configService.GetApp(appID)
}

// =============================================================================
// BUTTON OPERATIONS
// =============================================================================

// EditButton edits a button on a page
func (a *ConfigurationAppImpl) EditButton(pageID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error {
	cmd := NewEditButtonCommand(a.configService, pageID, buttonIndex, buttonConfig)

	result := a.commandExecutor.Execute(context.Background(), cmd)
	return result.Error
}

// EditAppButton edits a button on an app
func (a *ConfigurationAppImpl) EditAppButton(appID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error {
	cmd := NewEditAppButtonCommand(a.configService, appID, buttonIndex, buttonConfig)

	result := a.commandExecutor.Execute(context.Background(), cmd)
	return result.Error
}

// GetButton returns a button configuration
func (a *ConfigurationAppImpl) GetButton(pageID string, buttonIndex int) (*pkgconfig.ButtonConfig, error) {
	return a.configService.GetButton(pageID, buttonIndex)
}

// DeleteButton deletes a button configuration
func (a *ConfigurationAppImpl) DeleteButton(pageID string, buttonIndex int) error {
	cmd := NewDeleteButtonCommand(a.configService, pageID, buttonIndex)

	result := a.commandExecutor.Execute(context.Background(), cmd)
	return result.Error
}

// =============================================================================
// ICON OPERATIONS
// =============================================================================

// GetAvailableIcons returns all available icons
func (a *ConfigurationAppImpl) GetAvailableIcons() ([]domainconfig.IconInfo, error) {
	iconService := a.getIconService()
	if iconService == nil {
		return nil, fmt.Errorf("icon service not available")
	}
	return iconService.GetAvailableIcons()
}

// SearchIcons searches for icons matching a query
func (a *ConfigurationAppImpl) SearchIcons(query string) ([]domainconfig.IconInfo, error) {
	iconService := a.getIconService()
	if iconService == nil {
		return nil, fmt.Errorf("icon service not available")
	}
	return iconService.SearchIcons(query)
}

// ValidateIcon validates an icon name
func (a *ConfigurationAppImpl) ValidateIcon(iconName string) bool {
	iconService := a.getIconService()
	if iconService == nil {
		return false
	}
	return iconService.ValidateIcon(iconName)
}

// =============================================================================
// CONFIGURATION MANAGEMENT
// =============================================================================

// Save saves the current configuration
func (a *ConfigurationAppImpl) Save() error {
	cmd := NewSaveConfigCommand(a.configService)

	result := a.commandExecutor.Execute(context.Background(), cmd)
	return result.Error
}

// GetConfigPath returns the configuration file path
func (a *ConfigurationAppImpl) GetConfigPath() string {
	return a.configService.GetConfigPath()
}

// =============================================================================
// MIGRATION
// =============================================================================

// MigrateFromOldLocation migrates configuration from old location
func (a *ConfigurationAppImpl) MigrateFromOldLocation() error {
	hasOld, oldPath := a.configService.HasOldConfig()
	if !hasOld {
		return fmt.Errorf("no old configuration found")
	}

	newPath := a.configService.GetConfigPath()
	return a.configService.MigrateFromOldLocation(oldPath, newPath)
}

// HasOldConfig checks if old configuration exists
func (a *ConfigurationAppImpl) HasOldConfig() bool {
	hasOld, _ := a.configService.HasOldConfig()
	return hasOld
}

// =============================================================================
// PRIVATE HELPERS
// =============================================================================

// getIconService extracts the icon service from the config service
func (a *ConfigurationAppImpl) getIconService() domainconfig.IconService {
	// This is a bit of a hack - in a better design, we'd inject the icon service separately
	// For now, we'll assume the ConfigServiceImpl has access to it
	if impl, ok := a.configService.(*domainconfig.ConfigServiceImpl); ok {
		// We need to add a method to expose the icon service
		// For now, return nil and handle gracefully
		_ = impl
		return nil
	}
	return nil
}

// =============================================================================
// COMMAND IMPLEMENTATIONS
// =============================================================================

// CreatePageCommand creates a new page
type CreatePageCommand struct {
	commands.BaseCommand
	configService domainconfig.ConfigService
	name          string
	description   string
	result        *pkgconfig.PageLayout
}

// NewCreatePageCommand creates a new create page command
func NewCreatePageCommand(configService domainconfig.ConfigService, name, description string) *CreatePageCommand {
	return &CreatePageCommand{
		BaseCommand:   commands.NewBaseCommand(fmt.Sprintf("Create page '%s'", name), true),
		configService: configService,
		name:          name,
		description:   description,
	}
}

// Execute creates the page
func (c *CreatePageCommand) Execute(ctx context.Context) error {
	page, err := c.configService.CreatePage(c.name, c.description)
	if err != nil {
		return err
	}

	c.result = page
	return nil
}

// EditButtonCommand edits a button configuration
type EditButtonCommand struct {
	commands.BaseCommand
	configService domainconfig.ConfigService
	pageID        string
	buttonIndex   int
	buttonConfig  pkgconfig.ButtonConfig
	oldConfig     *pkgconfig.ButtonConfig
}

// NewEditButtonCommand creates a new edit button command
func NewEditButtonCommand(configService domainconfig.ConfigService, pageID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) *EditButtonCommand {
	return &EditButtonCommand{
		BaseCommand:   commands.NewBaseCommand(fmt.Sprintf("Edit button %d on page '%s'", buttonIndex, pageID), true),
		configService: configService,
		pageID:        pageID,
		buttonIndex:   buttonIndex,
		buttonConfig:  buttonConfig,
	}
}

// Execute updates the button configuration
func (c *EditButtonCommand) Execute(ctx context.Context) error {
	// Store old config for undo
	if oldConfig, err := c.configService.GetButton(c.pageID, c.buttonIndex); err == nil {
		c.oldConfig = oldConfig
	}

	return c.configService.UpdateButton(c.pageID, c.buttonIndex, c.buttonConfig)
}

// Undo restores the old button configuration
func (c *EditButtonCommand) Undo(ctx context.Context) error {
	if c.oldConfig != nil {
		return c.configService.UpdateButton(c.pageID, c.buttonIndex, *c.oldConfig)
	}
	return c.configService.DeleteButton(c.pageID, c.buttonIndex)
}

// EditAppButtonCommand edits an app button configuration
type EditAppButtonCommand struct {
	commands.BaseCommand
	configService domainconfig.ConfigService
	appID         string
	buttonIndex   int
	buttonConfig  pkgconfig.ButtonConfig
}

// NewEditAppButtonCommand creates a new edit app button command
func NewEditAppButtonCommand(configService domainconfig.ConfigService, appID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) *EditAppButtonCommand {
	return &EditAppButtonCommand{
		BaseCommand:   commands.NewBaseCommand(fmt.Sprintf("Edit button %d on app '%s'", buttonIndex, appID), false),
		configService: configService,
		appID:         appID,
		buttonIndex:   buttonIndex,
		buttonConfig:  buttonConfig,
	}
}

// Execute updates the app button configuration
func (c *EditAppButtonCommand) Execute(ctx context.Context) error {
	return c.configService.UpdateAppButton(c.appID, c.buttonIndex, c.buttonConfig)
}

// DeleteButtonCommand deletes a button configuration
type DeleteButtonCommand struct {
	commands.BaseCommand
	configService domainconfig.ConfigService
	pageID        string
	buttonIndex   int
}

// NewDeleteButtonCommand creates a new delete button command
func NewDeleteButtonCommand(configService domainconfig.ConfigService, pageID string, buttonIndex int) *DeleteButtonCommand {
	return &DeleteButtonCommand{
		BaseCommand:   commands.NewBaseCommand(fmt.Sprintf("Delete button %d from page '%s'", buttonIndex, pageID), false),
		configService: configService,
		pageID:        pageID,
		buttonIndex:   buttonIndex,
	}
}

// Execute deletes the button configuration
func (c *DeleteButtonCommand) Execute(ctx context.Context) error {
	return c.configService.DeleteButton(c.pageID, c.buttonIndex)
}

// SaveConfigCommand saves the configuration
type SaveConfigCommand struct {
	commands.BaseCommand
	configService domainconfig.ConfigService
}

// NewSaveConfigCommand creates a new save config command
func NewSaveConfigCommand(configService domainconfig.ConfigService) *SaveConfigCommand {
	return &SaveConfigCommand{
		BaseCommand:   commands.NewBaseCommand("Save configuration", false),
		configService: configService,
	}
}

// Execute saves the configuration
func (c *SaveConfigCommand) Execute(ctx context.Context) error {
	return c.configService.Save()
}