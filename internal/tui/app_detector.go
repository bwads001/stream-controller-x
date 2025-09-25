package tui

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// =============================================================================
// APP DETECTION SYSTEM
// =============================================================================

// AppInfo represents information about an installed application
type AppInfo struct {
	Name        string // User-friendly name
	Executable  string // Command to execute
	Description string // Brief description
	Category    string // Application category
	IconName    string // Desktop entry icon name
}

// AppDetector handles detection of installed applications
type AppDetector struct {
	apps []AppInfo
}

// NewAppDetector creates a new app detector
func NewAppDetector() *AppDetector {
	return &AppDetector{
		apps: []AppInfo{},
	}
}

// =============================================================================
// APP DISCOVERY
// =============================================================================

// DiscoverApps discovers all available applications on the system
func (d *AppDetector) DiscoverApps() error {
	var allApps []AppInfo
	
	// Discover from desktop entries
	desktopApps, err := d.discoverDesktopApps()
	if err == nil {
		allApps = append(allApps, desktopApps...)
	}
	
	// Discover from PATH
	pathApps := d.discoverPathApps()
	allApps = append(allApps, pathApps...)
	
	// Add common system applications
	systemApps := d.getCommonSystemApps()
	allApps = append(allApps, systemApps...)
	
	// Remove duplicates and sort
	d.apps = d.deduplicateApps(allApps)
	sort.Slice(d.apps, func(i, j int) bool {
		return d.apps[i].Name < d.apps[j].Name
	})
	
	return nil
}

// discoverDesktopApps finds applications from .desktop files
func (d *AppDetector) discoverDesktopApps() ([]AppInfo, error) {
	var apps []AppInfo
	
	// Common desktop entry directories
	desktopDirs := []string{
		"/usr/share/applications",
		"/usr/local/share/applications",
		filepath.Join(os.Getenv("HOME"), ".local/share/applications"),
		"/var/lib/flatpak/exports/share/applications",
		filepath.Join(os.Getenv("HOME"), ".local/share/flatpak/exports/share/applications"),
	}
	
	for _, dir := range desktopDirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		
		files, err := filepath.Glob(filepath.Join(dir, "*.desktop"))
		if err != nil {
			continue
		}
		
		for _, file := range files {
			app, err := d.parseDesktopFile(file)
			if err != nil {
				continue
			}
			apps = append(apps, app)
		}
	}
	
	return apps, nil
}

// parseDesktopFile parses a .desktop file and extracts app information
func (d *AppDetector) parseDesktopFile(filename string) (AppInfo, error) {
	file, err := os.Open(filename)
	if err != nil {
		return AppInfo{}, err
	}
	defer file.Close()
	
	var app AppInfo
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		if strings.HasPrefix(line, "Name=") && app.Name == "" {
			app.Name = strings.TrimPrefix(line, "Name=")
		} else if strings.HasPrefix(line, "Exec=") {
			exec := strings.TrimPrefix(line, "Exec=")
			// Clean up exec string (remove %f, %F, %u, %U etc.)
			exec = strings.Fields(exec)[0] // Take first word
			exec = strings.ReplaceAll(exec, "%f", "")
			exec = strings.ReplaceAll(exec, "%F", "")
			exec = strings.ReplaceAll(exec, "%u", "")
			exec = strings.ReplaceAll(exec, "%U", "")
			app.Executable = strings.TrimSpace(exec)
		} else if strings.HasPrefix(line, "Comment=") && app.Description == "" {
			app.Description = strings.TrimPrefix(line, "Comment=")
		} else if strings.HasPrefix(line, "Categories=") {
			categories := strings.TrimPrefix(line, "Categories=")
			if cat := d.extractMainCategory(categories); cat != "" {
				app.Category = cat
			}
		} else if strings.HasPrefix(line, "Icon=") {
			app.IconName = strings.TrimPrefix(line, "Icon=")
		} else if strings.HasPrefix(line, "NoDisplay=true") || strings.HasPrefix(line, "Hidden=true") {
			// Skip hidden applications
			return AppInfo{}, fmt.Errorf("hidden application")
		}
	}
	
	// Validate required fields
	if app.Name == "" || app.Executable == "" {
		return AppInfo{}, fmt.Errorf("incomplete desktop file")
	}
	
	// Set default category if not specified
	if app.Category == "" {
		app.Category = "Application"
	}
	
	return app, nil
}

// extractMainCategory extracts the main category from a Categories string
func (d *AppDetector) extractMainCategory(categories string) string {
	cats := strings.Split(categories, ";")
	
	// Priority order for main categories
	categoryMap := map[string]string{
		"AudioVideo": "Media",
		"Audio":      "Media", 
		"Video":      "Media",
		"Graphics":   "Graphics",
		"Photography": "Graphics",
		"Development": "Development",
		"Education":  "Education",
		"Game":       "Games",
		"Network":    "Network",
		"Office":     "Office",
		"Settings":   "Settings",
		"System":     "System",
		"Utility":    "Utilities",
	}
	
	for _, cat := range cats {
		cat = strings.TrimSpace(cat)
		if mapped, exists := categoryMap[cat]; exists {
			return mapped
		}
	}
	
	return ""
}

// discoverPathApps finds common applications from PATH
func (d *AppDetector) discoverPathApps() []AppInfo {
	var apps []AppInfo
	
	// Common CLI applications that users might want to launch
	commonApps := []string{
		"firefox", "chromium", "google-chrome", "brave",
		"code", "vim", "nvim", "emacs",
		"gimp", "inkscape", "blender",
		"vlc", "mpv", "mplayer",
		"libreoffice", "thunderbird",
		"steam", "lutris",
		"obs", "obs-studio",
		"discord", "telegram-desktop", "slack",
		"spotify", "rhythmbox",
		"nautilus", "dolphin", "thunar", "ranger",
		"terminal", "gnome-terminal", "konsole", "xterm",
	}
	
	for _, appName := range commonApps {
		if path, err := exec.LookPath(appName); err == nil {
			app := AppInfo{
				Name:        d.formatAppName(appName),
				Executable:  path,
				Description: fmt.Sprintf("%s application", d.formatAppName(appName)),
				Category:    d.guessCategory(appName),
			}
			apps = append(apps, app)
		}
	}
	
	return apps
}

// formatAppName converts executable name to user-friendly name
func (d *AppDetector) formatAppName(name string) string {
	// Special cases
	nameMap := map[string]string{
		"firefox":           "Firefox",
		"chromium":          "Chromium",
		"google-chrome":     "Google Chrome",
		"brave":             "Brave Browser",
		"code":              "Visual Studio Code",
		"nvim":              "Neovim",
		"gimp":              "GIMP",
		"vlc":               "VLC Media Player",
		"libreoffice":       "LibreOffice",
		"obs":               "OBS Studio",
		"obs-studio":        "OBS Studio",
		"telegram-desktop":  "Telegram",
		"gnome-terminal":    "GNOME Terminal",
		"nautilus":          "Files (Nautilus)",
	}
	
	if formatted, exists := nameMap[name]; exists {
		return formatted
	}
	
	// Capitalize first letter and replace hyphens with spaces
	formatted := strings.ReplaceAll(name, "-", " ")
	if len(formatted) > 0 {
		formatted = strings.ToUpper(formatted[:1]) + formatted[1:]
	}
	
	return formatted
}

// guessCategory guesses application category from name
func (d *AppDetector) guessCategory(name string) string {
	categories := map[string]string{
		"firefox":           "Network",
		"chromium":          "Network", 
		"google-chrome":     "Network",
		"brave":             "Network",
		"code":              "Development",
		"vim":               "Development",
		"nvim":              "Development",
		"emacs":             "Development",
		"gimp":              "Graphics",
		"inkscape":          "Graphics",
		"blender":           "Graphics",
		"vlc":               "Media",
		"mpv":               "Media",
		"spotify":           "Media",
		"rhythmbox":         "Media",
		"libreoffice":       "Office",
		"thunderbird":       "Office",
		"steam":             "Games",
		"lutris":            "Games",
		"obs":               "Media",
		"obs-studio":        "Media",
		"discord":           "Network",
		"telegram-desktop":  "Network",
		"slack":             "Network",
		"nautilus":          "System",
		"dolphin":           "System",
		"thunar":            "System",
		"ranger":            "System",
		"terminal":          "System",
		"gnome-terminal":    "System",
		"konsole":           "System",
		"xterm":             "System",
	}
	
	if cat, exists := categories[name]; exists {
		return cat
	}
	
	return "Application"
}

// getCommonSystemApps returns common system applications
func (d *AppDetector) getCommonSystemApps() []AppInfo {
	return []AppInfo{
		{
			Name:        "File Manager",
			Executable:  "xdg-open",
			Description: "Open default file manager",
			Category:    "System",
		},
		{
			Name:        "Text Editor",
			Executable:  "xdg-open",
			Description: "Open default text editor",
			Category:    "Utilities",
		},
		{
			Name:        "Web Browser",
			Executable:  "xdg-open",
			Description: "Open default web browser",
			Category:    "Network",
		},
		{
			Name:        "Terminal",
			Executable:  "x-terminal-emulator",
			Description: "Open terminal emulator",
			Category:    "System",
		},
	}
}

// deduplicateApps removes duplicate applications
func (d *AppDetector) deduplicateApps(apps []AppInfo) []AppInfo {
	seen := make(map[string]bool)
	var unique []AppInfo
	
	for _, app := range apps {
		key := fmt.Sprintf("%s_%s", app.Name, app.Executable)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, app)
		}
	}
	
	return unique
}

// =============================================================================
// PUBLIC INTERFACE
// =============================================================================

// GetAllApps returns all discovered applications
func (d *AppDetector) GetAllApps() []AppInfo {
	return d.apps
}

// GetAppsByCategory returns applications filtered by category
func (d *AppDetector) GetAppsByCategory(category string) []AppInfo {
	var filtered []AppInfo
	
	for _, app := range d.apps {
		if app.Category == category {
			filtered = append(filtered, app)
		}
	}
	
	return filtered
}

// GetCategories returns all available categories
func (d *AppDetector) GetCategories() []string {
	categorySet := make(map[string]bool)
	
	for _, app := range d.apps {
		categorySet[app.Category] = true
	}
	
	var categories []string
	for cat := range categorySet {
		categories = append(categories, cat)
	}
	
	sort.Strings(categories)
	return categories
}

// SearchApps searches for applications by name or description
func (d *AppDetector) SearchApps(query string) []AppInfo {
	if query == "" {
		return d.apps
	}
	
	query = strings.ToLower(query)
	var matches []AppInfo
	
	for _, app := range d.apps {
		if strings.Contains(strings.ToLower(app.Name), query) ||
		   strings.Contains(strings.ToLower(app.Description), query) ||
		   strings.Contains(strings.ToLower(app.Executable), query) {
			matches = append(matches, app)
		}
	}
	
	return matches
}

// GetAppByName finds an application by exact name match
func (d *AppDetector) GetAppByName(name string) *AppInfo {
	for _, app := range d.apps {
		if app.Name == name {
			return &app
		}
	}
	return nil
}

// GetAppByExecutable finds an application by executable path
func (d *AppDetector) GetAppByExecutable(executable string) *AppInfo {
	for _, app := range d.apps {
		if app.Executable == executable {
			return &app
		}
	}
	return nil
}