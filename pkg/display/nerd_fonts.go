package display

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
)

//go:embed SymbolsNerdFont-Regular.ttf
var nerdFontData []byte

var (
	nerdFont     *truetype.Font
	fontContexts map[float64]*freetype.Context // Cache contexts for different sizes
)

func init() {
	fontContexts = make(map[float64]*freetype.Context)
	
	// Parse the embedded font
	var err error
	nerdFont, err = truetype.Parse(nerdFontData)
	if err != nil {
		panic(fmt.Sprintf("Failed to parse embedded Nerd Font: %v", err))
	}
}


// GetFontContext returns a cached freetype context for the given size
func GetFontContext(size float64) *freetype.Context {
	if nerdFont == nil {
		return nil
	}
	
	// Check cache
	if ctx, exists := fontContexts[size]; exists {
		return ctx
	}
	
	// Create new context
	ctx := freetype.NewContext()
	ctx.SetFont(nerdFont)
	ctx.SetFontSize(size)
	ctx.SetDPI(72)
	
	// Cache it
	fontContexts[size] = ctx
	return ctx
}

// DrawNerdFontIcon draws a Nerd Font icon on an image
func DrawNerdFontIcon(img draw.Image, iconName string, x, y int, size float64, color color.Color) error {
	// Determine what to draw
	var icon string
	
	// Handle different icon formats:
	// 1. Friendly name: "fa-chrome", "md-folder", "cod-account" (NEW)
	// 2. Hex codepoint: "f060" or "0xf060" 
	// 3. Unicode escape: "\uf060"
	// 4. Direct unicode character
	
	if iconName == "" {
		icon = "?" // Default for empty
	} else if iconName[0] == '\\' && len(iconName) >= 5 {
		// Unicode escape sequence like "\uf060"
		var codepoint int
		fmt.Sscanf(iconName[2:], "%x", &codepoint)
		icon = string(rune(codepoint))
	} else if (len(iconName) == 4 && isHex(iconName)) || 
	          (len(iconName) == 6 && iconName[:2] == "0x" && isHex(iconName[2:])) {
		// Hex codepoint
		var codepoint int
		if len(iconName) == 4 {
			fmt.Sscanf(iconName, "%x", &codepoint)
		} else {
			fmt.Sscanf(iconName[2:], "%x", &codepoint)
		}
		icon = string(rune(codepoint))
	} else {
		// Try to lookup friendly name like "fa-chrome", "md-folder", etc.
		unicode, err := GetIconUnicodeByName(iconName)
		if err != nil {
			return fmt.Errorf("icon name '%s' not found: %v", iconName, err)
		}
		icon = unicode
	}
	
	ctx := GetFontContext(size)
	if ctx == nil {
		return fmt.Errorf("font not loaded")
	}
	
	// Set drawing parameters
	ctx.SetClip(img.Bounds())
	ctx.SetDst(img)
	ctx.SetSrc(image.NewUniform(color))
	
	// Draw at the given position
	pt := freetype.Pt(x, y)
	
	// Draw the icon
	_, err := ctx.DrawString(icon, pt)
	return err
}


// isHex checks if a string contains only hexadecimal characters
func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}


// DrawButtonNerdFont draws a Nerd Font icon centered on a button
func (d *Display) DrawButtonNerdFont(buttonIndex int, iconName string, iconColor, bgColor color.Color) error {
	// Create image for the button
	img := image.NewRGBA(image.Rect(0, 0, BUTTON_SIZE, BUTTON_SIZE))
	
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)
	
	// Draw icon centered
	iconSize := 56.0
	// Empirically determined centering values for 90x90 button
	centerX := 25  // Horizontal position
	centerY := 55  // Vertical baseline position
	
	if err := DrawNerdFontIcon(img, iconName, centerX, centerY, iconSize, iconColor); err != nil {
		// Return error - no fallback
		return fmt.Errorf("failed to draw icon %s: %v", iconName, err)
	}
	
	// Convert and send to device
	return d.DrawButton(buttonIndex, img)
}

