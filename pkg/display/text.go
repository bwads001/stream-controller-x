package display

import (
	"image"
	"image/color"
	"image/draw"
	
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// TextOptions configures text rendering
type TextOptions struct {
	Color      color.Color
	Background color.Color
	Size       float64 // Font size in points
	Centered   bool
	Font       font.Face
}

// DefaultTextOptions returns sensible defaults
func DefaultTextOptions() TextOptions {
	return TextOptions{
		Color:      color.White,
		Background: color.Black,
		Size:       24,
		Centered:   true,
		Font:       basicfont.Face7x13,
	}
}

// DrawButtonTextWithOptions draws text on a button with full options
func (d *Display) DrawButtonTextWithOptions(buttonIndex int, text string, opts *TextOptions) error {
	if opts == nil {
		defaultOpts := DefaultTextOptions()
		opts = &defaultOpts
	}

	// Create image for the button
	img := image.NewRGBA(image.Rect(0, 0, BUTTON_SIZE, BUTTON_SIZE))
	
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{opts.Background}, image.Point{}, draw.Src)
	
	// Calculate text position
	x, y := 10, BUTTON_SIZE/2 // Default: left-aligned, center vertically
	if opts.Centered {
		// Rough centering (would be better with proper font metrics)
		textWidth := len(text) * 7 // Approximate for basic font
		x = (BUTTON_SIZE - textWidth) / 2
	}
	
	// Draw the text
	point := fixed.Point26_6{
		X: fixed.Int26_6(x * 64),
		Y: fixed.Int26_6(y * 64),
	}
	
	drawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(opts.Color),
		Face: opts.Font,
		Dot:  point,
	}
	drawer.DrawString(text)
	
	// Convert and send to button
	return d.DrawButton(buttonIndex, img)
}

// DrawButtonTextLabel draws text as a large centered label (1-3 characters)
// Deprecated: Use DrawButtonIcon from icons.go which supports Nerd Fonts
func (d *Display) DrawButtonTextLabel(buttonIndex int, icon string, fg, bg color.Color) error {
	// Create image
	img := image.NewRGBA(image.Rect(0, 0, BUTTON_SIZE, BUTTON_SIZE))
	
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)
	
	// Draw border for visual separation
	borderColor := color.RGBA{64, 64, 64, 255}
	for x := 0; x < BUTTON_SIZE; x++ {
		img.Set(x, 0, borderColor)
		img.Set(x, BUTTON_SIZE-1, borderColor)
	}
	for y := 0; y < BUTTON_SIZE; y++ {
		img.Set(0, y, borderColor)
		img.Set(BUTTON_SIZE-1, y, borderColor)
	}
	
	// Draw icon text (larger, centered)
	// For now using basic font, but we should load a better font
	textWidth := len(icon) * 7
	x := (BUTTON_SIZE - textWidth) / 2
	y := BUTTON_SIZE/2 + 4 // Slight vertical adjustment
	
	point := fixed.Point26_6{
		X: fixed.Int26_6(x * 64),
		Y: fixed.Int26_6(y * 64),
	}
	
	drawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(fg),
		Face: basicfont.Face7x13,
		Dot:  point,
	}
	drawer.DrawString(icon)
	
	return d.DrawButton(buttonIndex, img)
}

// LoadFont loads a TrueType/OpenType font from file
func LoadFont(fontPath string, size float64) (font.Face, error) {
	// This would load a custom font file
	// For now, return basic font
	return basicfont.Face7x13, nil
}