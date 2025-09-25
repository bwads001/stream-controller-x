package config

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the complete configuration
type Config struct {
	Device     DeviceConfig     `yaml:"device"`
	Navigation NavigationConfig `yaml:"navigation"`
	Pages      []PageLayout     `yaml:"pages"`
	Apps       []AppConfig      `yaml:"apps"`
}

// DeviceConfig holds device settings
type DeviceConfig struct {
	Brightness      int  `yaml:"brightness"`
	AutoSwitchApps bool `yaml:"auto_switch_apps"`
}

// NavigationConfig defines navigation button mappings
type NavigationConfig struct {
	PrevPageButton *int `yaml:"prev_page_button"`
	NextPageButton *int `yaml:"next_page_button"`
}

// PageLayout represents a page of buttons (matches our TUI system)
type PageLayout struct {
	Name        string                `yaml:"name"`
	Description string                `yaml:"description"`
	Buttons     map[int]ButtonConfig  `yaml:"buttons"` // No pointers - clean structure
}

// PageConfig is an alias for PageLayout for backward compatibility with daemon
type PageConfig = PageLayout

// ButtonConfig represents a single button configuration (matches original razer-stream-deck format)
type ButtonConfig struct {
	Type       string      `yaml:"type"`       // command, url, keyboard, folder, clock, page_nav
	Label      string      `yaml:"label"`
	Icon       string      `yaml:"icon"`
	BgColor    ColorRGBA   `yaml:"bg_color"`
	TextColor  ColorRGBA   `yaml:"text_color"`

	// Original format fields - preserved for compatibility
	App        string   `yaml:"app,omitempty"`         // App name (original format)
	URL        string   `yaml:"url,omitempty"`         // For url type
	Command    string   `yaml:"command,omitempty"`     // For command type
	Args       []string `yaml:"args,omitempty"`        // Command arguments
	Keys       string   `yaml:"keys,omitempty"`        // For keyboard type
	Path       string   `yaml:"path,omitempty"`        // For folder type
	Format     string   `yaml:"format,omitempty"`      // For clock type
	PageAction string   `yaml:"page_action,omitempty"` // For page_nav type: next, prev
	PageTarget int      `yaml:"page_target,omitempty"` // For page_nav type: target page index
}

// ColorRGBA represents an RGBA color (matches our form system)
type ColorRGBA struct {
	R uint8 `yaml:"r"`
	G uint8 `yaml:"g"`
	B uint8 `yaml:"b"`
	A uint8 `yaml:"a"`
}

// ToColor converts ColorRGBA to color.Color
func (c ColorRGBA) ToColor() color.Color {
	return color.RGBA{c.R, c.G, c.B, c.A}
}

// No backward compatibility - ColorRGBA is the only color type

// AppConfig represents an application-specific configuration
type AppConfig struct {
	Name         string                `yaml:"name"`
	DetectWindow string                `yaml:"detect_window"`
	Activation   string                `yaml:"activation"`
	Buttons      map[int]ButtonConfig  `yaml:"buttons"`
}

// LoadConfig loads configuration from a YAML file, falling back to defaults
func LoadConfig(path string) (*Config, error) {
	// Try to load existing config
	data, err := os.ReadFile(path)
	if err != nil {
		// Config file doesn't exist, create default config
		defaultConfig := GetDefaultConfig()
		if err := SaveConfig(defaultConfig, path); err != nil {
			// Log error but return default config anyway
			fmt.Printf("Warning: Could not save default config: %v\n", err)
		}
		return defaultConfig, nil
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Ensure we have at least default pages if none exist
	if len(config.Pages) == 0 {
		defaultConfig := GetDefaultConfig()
		config.Pages = defaultConfig.Pages
		// Save the updated config
		if err := SaveConfig(&config, path); err != nil {
			fmt.Printf("Warning: Could not save updated config: %v\n", err)
		}
	}

	return &config, nil
}

// SaveConfig saves configuration to a YAML file
func SaveConfig(config *Config, path string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetConfigPath returns the default config path
func GetConfigPath() string {
	home, _ := os.UserHomeDir()
	// Config location
	return filepath.Join(home, ".config", "stream-controller-x", "config.yaml")
}

// GetDefaultConfig returns the exact original razer-stream-deck configuration
func GetDefaultConfig() *Config {
	return &Config{
		Device: DeviceConfig{
			Brightness:     80,
			AutoSwitchApps: true,
		},
		Navigation: NavigationConfig{
			PrevPageButton: nil,
			NextPageButton: nil,
		},
		Pages: []PageLayout{
			{
				Name: "Main",
				Buttons: map[int]ButtonConfig{
					0: {
						Type:      "command",
						Label:     "Chromium",
						Icon:      "",
						BgColor:   ColorRGBA{R: 33, G: 150, B: 243, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						App:       "Chromium",
						Command:   "chromium",
					},
					1: {
						Type:      "command",
						Label:     "Slack",
						Icon:      "fa-slack",
						BgColor:   ColorRGBA{R: 25, G: 25, B: 25, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						App:       "Slack",
						Command:   "slack",
					},
					14: {
						Type:      "page_nav",
						Label:     "Next Page",
						Icon:      "fa-arrow-right",
						BgColor:   ColorRGBA{R: 50, G: 50, B: 50, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
					},
				},
			},
			{
				Name:        "Media",
				Description: "Audio and media control buttons",
				Buttons: map[int]ButtonConfig{
					0: {
						Type:      "keyboard",
						Label:     "Play/Pause",
						Icon:      "play",
						BgColor:   ColorRGBA{R: 76, G: 175, B: 80, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Keys:      "XF86AudioPlay",
					},
					1: {
						Type:      "keyboard",
						Label:     "Previous",
						Icon:      "backward",
						BgColor:   ColorRGBA{R: 33, G: 150, B: 243, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Keys:      "XF86AudioPrev",
					},
					2: {
						Type:      "keyboard",
						Label:     "Next",
						Icon:      "forward",
						BgColor:   ColorRGBA{R: 33, G: 150, B: 243, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Keys:      "XF86AudioNext",
					},
					5: {
						Type:      "command",
						Label:     "Volume Up",
						Icon:      "volume-up",
						BgColor:   ColorRGBA{R: 76, G: 175, B: 80, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Command:   "pactl",
						Args:      []string{"set-sink-volume", "@DEFAULT_SINK@", "+5%"},
					},
					6: {
						Type:      "command",
						Label:     "Volume Down",
						Icon:      "volume-down",
						BgColor:   ColorRGBA{R: 255, G: 152, B: 0, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Command:   "pactl",
						Args:      []string{"set-sink-volume", "@DEFAULT_SINK@", "-5%"},
					},
					7: {
						Type:      "command",
						Label:     "Mute",
						Icon:      "volume-mute",
						BgColor:   ColorRGBA{R: 158, G: 158, B: 158, A: 255},
						TextColor: ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						Command:   "pactl",
						Args:      []string{"set-sink-mute", "@DEFAULT_SINK@", "toggle"},
					},
					13: {
						Type:       "page_nav",
						Label:      "Prev",
						Icon:       "arrow-left",
						BgColor:    ColorRGBA{R: 96, G: 125, B: 139, A: 255},
						TextColor:  ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						PageAction: "prev",
					},
					14: {
						Type:       "page_nav",
						Label:      "Next",
						Icon:       "arrow-right",
						BgColor:    ColorRGBA{R: 96, G: 125, B: 139, A: 255},
						TextColor:  ColorRGBA{R: 255, G: 255, B: 255, A: 255},
						PageAction: "next",
					},
				},
			},
		},
		Apps: []AppConfig{
			{
				Name:         "gimp",
				DetectWindow: "GNU Image Manipulation Program",
				Activation:   "auto",
				Buttons:      map[int]ButtonConfig{},
			},
		},
	}
}

// GetIconPath returns the path to an icon file
func GetIconPath(iconName string) string {
	if iconName == "" {
		return ""
	}
	
	home, _ := os.UserHomeDir()
	
	// Check multiple locations
	paths := []string{
		filepath.Join(home, ".config", "stream-controller-x", "icons", iconName),
		filepath.Join(home, ".config", "stream-controller-x", "icons", iconName+".png"),
		filepath.Join("assets", "icons", iconName),
		filepath.Join("assets", "icons", iconName+".png"),
	}
	
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	
	return iconName // Return as-is, maybe it's a full path
}