package display

import (
	"fmt"
	"sort"
	"strings"

	"golang.org/x/image/font/sfnt"
)

// GlyphInfo represents information about a glyph
type GlyphInfo struct {
	Name    string // User-friendly name like "fa-chrome", "md-folder"
	Unicode string // Unicode character
	Hex     string // Hex representation like "U+F060"
}

// GetAllGlyphsWithInfo returns detailed information about all available glyphs
func GetAllGlyphsWithInfo() ([]GlyphInfo, error) {
	if nerdFont == nil {
		return nil, fmt.Errorf("font not loaded")
	}

	// Convert truetype.Font to sfnt.Font for name extraction
	sfntFont, err := sfnt.Parse(nerdFontData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse font for glyph names: %v", err)
	}

	var glyphInfos []GlyphInfo

	// Define Unicode ranges where Nerd Font icons are located
	ranges := []struct {
		start, end rune
		name       string
	}{
		{0xE000, 0xF8FF, "Private Use Area"},     // Main Nerd Font range
		{0xF0000, 0xFFFFF, "Supplementary Private Use Area-A"},
		{0x100000, 0x10FFFF, "Supplementary Private Use Area-B"},
		{0x2190, 0x21FF, "Arrows"},              // Arrow symbols
		{0x2600, 0x26FF, "Miscellaneous Symbols"},
		{0x2700, 0x27BF, "Dingbats"},
		{0x1F300, 0x1F5FF, "Miscellaneous Symbols and Pictographs"},
		{0x1F600, 0x1F64F, "Emoticons"},
		{0x1F680, 0x1F6FF, "Transport and Map Symbols"},
		{0x1F700, 0x1F77F, "Alchemical Symbols"},
		{0x1F780, 0x1F7FF, "Geometric Shapes Extended"},
		{0x1F800, 0x1F8FF, "Supplemental Arrows-C"},
	}

	for _, r := range ranges {
		for codepoint := r.start; codepoint <= r.end; codepoint++ {
			// Check if glyph exists in font
			glyphIndex, err := sfntFont.GlyphIndex(nil, codepoint)
			if err != nil {
				continue
			}
			if glyphIndex == 0 { // 0 means glyph doesn't exist
				continue
			}

			info := GlyphInfo{
				Unicode: string(codepoint),
				Hex:     fmt.Sprintf("U+%04X", codepoint),
			}

			// Extract PostScript name from font
			name, err := extractGlyphName(sfntFont, glyphIndex)
			if err != nil || name == "" || strings.HasPrefix(name, ".notdef") {
				// Skip glyphs without proper names
				continue
			}

			// Clean up the name for user display
			info.Name = cleanGlyphName(name)
			if info.Name == "" {
				// Skip if cleaned name is empty
				continue
			}

			glyphInfos = append(glyphInfos, info)
		}
	}

	// Sort by name for better user experience
	sort.Slice(glyphInfos, func(i, j int) bool {
		return glyphInfos[i].Name < glyphInfos[j].Name
	})

	return glyphInfos, nil
}

// extractGlyphName attempts to extract the PostScript name for a glyph
func extractGlyphName(font *sfnt.Font, glyphIndex sfnt.GlyphIndex) (string, error) {
	// Use the built-in GlyphName method to get the PostScript name
	var buf sfnt.Buffer
	name, err := font.GlyphName(&buf, glyphIndex)
	if err != nil {
		return "", fmt.Errorf("failed to get glyph name: %v", err)
	}

	// Skip unnamed glyphs and notdef glyphs
	if name == "" || strings.HasPrefix(name, ".notdef") || strings.HasPrefix(name, ".null") {
		return "", fmt.Errorf("glyph has no valid name")
	}

	return name, nil
}

// cleanGlyphName converts a PostScript glyph name to a user-friendly format
func cleanGlyphName(psName string) string {
	name := psName

	// Handle Nerd Font naming patterns - keep uni names for now to see if we're missing icons
	// if strings.HasPrefix(name, "uni") && len(name) == 7 {
	//     // Skip Unicode-based names like "uniE001" - these aren't useful
	//     return ""
	// }

	// Convert to lowercase for consistency
	name = strings.ToLower(name)

	// Clean up common PostScript naming conventions
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ReplaceAll(name, ".", "-")

	// Handle common Nerd Font prefixes
	if strings.HasPrefix(name, "nf-") {
		// Already has nerd font prefix, keep as-is
		return name
	}

	// Skip empty names after cleanup
	if name == "" {
		return ""
	}

	return name
}

// GetIconUnicodeByName finds the Unicode string for a given icon name
func GetIconUnicodeByName(iconName string) (string, error) {
	glyphInfos, err := GetAllGlyphsWithInfo()
	if err != nil {
		return "", err
	}

	// Search for the icon by name
	for _, glyph := range glyphInfos {
		if glyph.Name == iconName {
			return glyph.Unicode, nil
		}
	}

	return "", fmt.Errorf("icon %s not found", iconName)
}

// GetAvailableIcons returns all available icon names from the font
func GetAvailableIcons() []string {
	glyphInfos, err := GetAllGlyphsWithInfo()
	if err != nil {
		return []string{} // Return empty list on error
	}

	var icons []string
	for _, glyph := range glyphInfos {
		icons = append(icons, glyph.Name)
	}

	return icons
}