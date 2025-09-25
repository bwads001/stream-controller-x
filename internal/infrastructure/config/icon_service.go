package config

import (
	"fmt"
	"strings"

	domainconfig "github.com/bryan/stream-controller-x/internal/domain/config"
	"github.com/bryan/stream-controller-x/pkg/display"
)

// NerdFontIconService implements IconService using the Nerd Font glyph discovery system
type NerdFontIconService struct {
	// Cache for performance
	iconCache []domainconfig.IconInfo
	cacheLoaded bool
}

// NewNerdFontIconService creates a new icon service using Nerd Fonts
func NewNerdFontIconService() *NerdFontIconService {
	return &NerdFontIconService{}
}

// GetAvailableIcons returns all available icons from Nerd Fonts
func (s *NerdFontIconService) GetAvailableIcons() ([]domainconfig.IconInfo, error) {
	if !s.cacheLoaded {
		if err := s.loadIconCache(); err != nil {
			return nil, err
		}
	}
	return s.iconCache, nil
}

// SearchIcons searches for icons matching the query
func (s *NerdFontIconService) SearchIcons(query string) ([]domainconfig.IconInfo, error) {
	allIcons, err := s.GetAvailableIcons()
	if err != nil {
		return nil, err
	}

	query = strings.ToLower(query)
	var matchingIcons []domainconfig.IconInfo

	for _, icon := range allIcons {
		// Search in name, description, and tags
		if strings.Contains(strings.ToLower(icon.Name), query) ||
			strings.Contains(strings.ToLower(icon.Description), query) {
			matchingIcons = append(matchingIcons, icon)
			continue
		}

		// Search in tags
		for _, tag := range icon.Tags {
			if strings.Contains(strings.ToLower(tag), query) {
				matchingIcons = append(matchingIcons, icon)
				break
			}
		}
	}

	return matchingIcons, nil
}

// ValidateIcon checks if an icon name is valid
func (s *NerdFontIconService) ValidateIcon(iconName string) bool {
	if iconName == "" {
		return true // Empty icon is valid (no icon)
	}

	// Quick validation using the display package
	_, err := display.GetIconUnicodeByName(iconName)
	return err == nil
}

// GetIconInfo returns detailed information about an icon
func (s *NerdFontIconService) GetIconInfo(iconName string) (*domainconfig.IconInfo, error) {
	allIcons, err := s.GetAvailableIcons()
	if err != nil {
		return nil, err
	}

	for _, icon := range allIcons {
		if icon.Name == iconName {
			return &icon, nil
		}
	}

	return nil, fmt.Errorf("icon not found: %s", iconName)
}

// GetIconUnicode returns the Unicode string for an icon name
func (s *NerdFontIconService) GetIconUnicode(iconName string) (string, error) {
	return display.GetIconUnicodeByName(iconName)
}

// loadIconCache loads all available icons into the cache
func (s *NerdFontIconService) loadIconCache() error {
	glyphInfos, err := display.GetAllGlyphsWithInfo()
	if err != nil {
		return fmt.Errorf("failed to load glyphs: %w", err)
	}

	s.iconCache = make([]domainconfig.IconInfo, len(glyphInfos))
	for i, glyph := range glyphInfos {
		s.iconCache[i] = domainconfig.IconInfo{
			Name:        glyph.Name,
			Unicode:     glyph.Unicode,
			Category:    s.categorizeIcon(glyph.Name),
			Description: s.generateDescription(glyph.Name),
			Tags:        s.generateTags(glyph.Name),
		}
	}

	s.cacheLoaded = true
	return nil
}

// categorizeIcon attempts to categorize an icon based on its name
func (s *NerdFontIconService) categorizeIcon(name string) string {
	name = strings.ToLower(name)

	categories := map[string][]string{
		"file":        {"file", "folder", "document", "doc", "pdf", "txt"},
		"development": {"code", "git", "github", "terminal", "bash", "python", "go", "js", "html", "css"},
		"media":       {"music", "sound", "video", "play", "pause", "volume", "speaker"},
		"ui":          {"arrow", "chevron", "plus", "minus", "close", "menu", "settings", "cog"},
		"social":      {"twitter", "facebook", "linkedin", "slack", "discord", "telegram"},
		"system":      {"power", "battery", "wifi", "network", "bluetooth", "usb"},
		"misc":        {"star", "heart", "bookmark", "flag", "tag", "calendar", "clock"},
	}

	for category, keywords := range categories {
		for _, keyword := range keywords {
			if strings.Contains(name, keyword) {
				return category
			}
		}
	}

	return "general"
}

// generateDescription creates a user-friendly description for an icon
func (s *NerdFontIconService) generateDescription(name string) string {
	// Clean up the name for display
	description := strings.ReplaceAll(name, "-", " ")
	description = strings.ReplaceAll(description, "_", " ")

	// Remove common prefixes
	prefixes := []string{"fa ", "md ", "oct ", "nf ", "dev ", "fae ", "fab ", "far ", "fas "}
	for _, prefix := range prefixes {
		if strings.HasPrefix(description, prefix) {
			description = strings.TrimPrefix(description, prefix)
			break
		}
	}

	// Capitalize first letter of each word
	words := strings.Fields(description)
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}

// generateTags creates search tags for an icon
func (s *NerdFontIconService) generateTags(name string) []string {
	name = strings.ToLower(name)
	var tags []string

	// Add the base name as a tag
	tags = append(tags, name)

	// Split by common separators
	parts := strings.FieldsFunc(name, func(c rune) bool {
		return c == '-' || c == '_' || c == '.'
	})

	for _, part := range parts {
		if len(part) > 2 { // Only add meaningful parts
			tags = append(tags, part)
		}
	}

	// Add semantic tags based on name patterns
	semanticTags := map[string][]string{
		"arrow":   {"navigation", "direction", "pointer"},
		"file":    {"document", "storage", "data"},
		"folder":  {"directory", "organization", "storage"},
		"play":    {"media", "video", "audio", "start"},
		"pause":   {"media", "video", "audio", "stop"},
		"volume":  {"audio", "sound", "speaker"},
		"github":  {"git", "version-control", "development"},
		"slack":   {"communication", "chat", "team"},
		"chrome":  {"browser", "web", "internet"},
		"firefox": {"browser", "web", "internet"},
	}

	for pattern, additionalTags := range semanticTags {
		if strings.Contains(name, pattern) {
			tags = append(tags, additionalTags...)
		}
	}

	// Remove duplicates
	uniqueTags := make(map[string]bool)
	var result []string
	for _, tag := range tags {
		if !uniqueTags[tag] {
			uniqueTags[tag] = true
			result = append(result, tag)
		}
	}

	return result
}