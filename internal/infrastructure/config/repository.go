package config

import (
	"fmt"
	"os"

	"github.com/bryan/stream-controller-x/internal/domain/primitives"
	pkgconfig "github.com/bryan/stream-controller-x/pkg/config"
)

// FileConfigRepository implements the ConfigRepository interface using file system
type FileConfigRepository struct {
	// No additional state needed - stateless repository
}

// NewFileConfigRepository creates a new file-based config repository
func NewFileConfigRepository() *FileConfigRepository {
	return &FileConfigRepository{}
}

// Load loads configuration from the specified path
func (r *FileConfigRepository) Load(path string) (*pkgconfig.Config, error) {
	cfg, err := pkgconfig.LoadConfig(path)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save saves configuration to the specified path
func (r *FileConfigRepository) Save(cfg *pkgconfig.Config, path string) error {
	return pkgconfig.SaveConfig(cfg, path)
}

// Exists checks if a configuration file exists at the path
func (r *FileConfigRepository) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Migrate copies configuration from old path to new path
func (r *FileConfigRepository) Migrate(oldPath, newPath string) error {
	// Load from old location
	cfg, err := r.Load(oldPath)
	if err != nil {
		return err
	}

	// Save to new location
	if err := r.Save(cfg, newPath); err != nil {
		return err
	}

	// Optionally, we could archive or remove the old config here
	// For safety, we'll leave the old one in place

	return nil
}

// Validate validates a configuration structure
func (r *FileConfigRepository) Validate(cfg *pkgconfig.Config) primitives.ValidationErrors {
	var errors primitives.ValidationErrors

	// Basic structure validation
	if cfg == nil {
		errors.Add("config", "required", "configuration cannot be nil", cfg)
		return errors
	}

	// Device config validation
	if cfg.Device.Brightness < 0 || cfg.Device.Brightness > 100 {
		errors.Add("device.brightness", "range", "brightness must be between 0 and 100", cfg.Device.Brightness)
	}

	// Page validation
	for i, page := range cfg.Pages {
		pageErrors := r.validatePage(page, i)
		errors = append(errors, pageErrors...)
	}

	// App validation
	for i, app := range cfg.Apps {
		appErrors := r.validateApp(app, i)
		errors = append(errors, appErrors...)
	}

	return errors
}

// validatePage validates a single page configuration
func (r *FileConfigRepository) validatePage(page pkgconfig.PageLayout, index int) primitives.ValidationErrors {
	var errors primitives.ValidationErrors
	prefix := fmt.Sprintf("pages[%d]", index)

	if page.Name == "" {
		errors.Add(prefix+".name", "required", "page name is required", page.Name)
	}

	// Validate buttons
	for buttonIndex, button := range page.Buttons {
		buttonErrors := r.validateButton(button, fmt.Sprintf("%s.buttons[%d]", prefix, buttonIndex))
		errors = append(errors, buttonErrors...)
	}

	return errors
}

// validateApp validates a single app configuration
func (r *FileConfigRepository) validateApp(app pkgconfig.AppConfig, index int) primitives.ValidationErrors {
	var errors primitives.ValidationErrors
	prefix := fmt.Sprintf("apps[%d]", index)

	if app.Name == "" {
		errors.Add(prefix+".name", "required", "app name is required", app.Name)
	}

	if app.DetectWindow == "" {
		errors.Add(prefix+".detect_window", "required", "detect window is required", app.DetectWindow)
	}

	// Validate buttons
	for buttonIndex, button := range app.Buttons {
		buttonErrors := r.validateButton(button, fmt.Sprintf("%s.buttons[%d]", prefix, buttonIndex))
		errors = append(errors, buttonErrors...)
	}

	return errors
}

// validateButton validates a single button configuration
func (r *FileConfigRepository) validateButton(button pkgconfig.ButtonConfig, prefix string) primitives.ValidationErrors {
	var errors primitives.ValidationErrors

	// Required fields
	if button.Type == "" {
		errors.Add(prefix+".type", "required", "button type is required", button.Type)
	}

	if button.Label == "" {
		errors.Add(prefix+".label", "required", "button label is required", button.Label)
	}

	// Type-specific validation
	switch button.Type {
	case "command":
		if button.Command == "" {
			errors.Add(prefix+".command", "required", "command is required for command type", button.Command)
		}
	case "keyboard":
		if button.Keys == "" {
			errors.Add(prefix+".keys", "required", "keys are required for keyboard type", button.Keys)
		}
	case "url":
		if button.URL == "" {
			errors.Add(prefix+".url", "required", "URL is required for URL type", button.URL)
		}
	case "page_nav":
		if button.PageAction == "" {
			errors.Add(prefix+".page_action", "required", "page action is required for page navigation", button.PageAction)
		}
		validActions := []string{"next", "prev", "goto"}
		if !contains(validActions, button.PageAction) {
			errors.Add(prefix+".page_action", "invalid", "invalid page action", button.PageAction)
		}
	case "clock":
		// No additional validation for clock type
	case "text":
		// No additional validation for text type
	default:
		errors.Add(prefix+".type", "invalid", "invalid button type", button.Type)
	}

	return errors
}

// Helper function to check if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}