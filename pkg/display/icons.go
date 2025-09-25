package display

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	// Standard image format support
	_ "image/gif"
	_ "image/jpeg"
)

// DrawButtonIcon draws a Nerd Font icon or text on a button
func (d *Display) DrawButtonIcon(buttonIndex int, iconName string) error {
	// Use default colors if not specified
	iconColor := color.White
	bgColor := color.Black
	
	// Try to use Nerd Font icon
	return d.DrawButtonNerdFont(buttonIndex, iconName, iconColor, bgColor)
}

// DrawButtonText draws text on a button with background color
func (d *Display) DrawButtonText(buttonIndex int, text string, textColor, bgColor color.Color) error {
	// Create text image
	img := CreateTextImage(text, BUTTON_SIZE, BUTTON_SIZE, textColor, bgColor)
	
	return d.DrawButton(buttonIndex, img)
}

// LoadImage loads an image file (supports PNG, JPEG, GIF)
func LoadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return img, nil
}

// ScaleImageToFit scales an image to fit within the given dimensions while maintaining aspect ratio
func ScaleImageToFit(img image.Image, maxWidth, maxHeight int) image.Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// If image already fits, return as-is
	if width <= maxWidth && height <= maxHeight {
		return img
	}

	// Calculate scale factor (maintain aspect ratio)
	scaleX := float64(maxWidth) / float64(width)
	scaleY := float64(maxHeight) / float64(height)
	scale := scaleX
	if scaleY < scaleX {
		scale = scaleY
	}

	newWidth := int(float64(width) * scale)
	newHeight := int(float64(height) * scale)

	// Create new image centered in the target size
	newImg := image.NewRGBA(image.Rect(0, 0, maxWidth, maxHeight))
	
	// Fill with black background
	draw.Draw(newImg, newImg.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	
	// Center the scaled image
	offsetX := (maxWidth - newWidth) / 2
	offsetY := (maxHeight - newHeight) / 2
	
	// Simple nearest-neighbor scaling (could be improved with better scaling)
	for y := 0; y < newHeight; y++ {
		for x := 0; x < newWidth; x++ {
			srcX := int(float64(x) / scale)
			srcY := int(float64(y) / scale)
			if srcX < width && srcY < height {
				newImg.Set(x+offsetX, y+offsetY, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
			}
		}
	}

	return newImg
}

// CreateTextImage creates a simple text image (basic implementation)
func CreateTextImage(text string, width, height int, textColor, bgColor color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Fill background
	draw.Draw(img, img.Bounds(), &image.Uniform{bgColor}, image.Point{}, draw.Src)
	
	// Simple text rendering (just draw the first character large for now)
	// This is a very basic implementation - could be improved with a proper font library
	if len(text) > 0 {
		drawSimpleChar(img, rune(text[0]), width/2, height/2, textColor, 32)
	}
	
	return img
}

// drawSimpleChar draws a simple character (very basic bitmap fonts)
func drawSimpleChar(img *image.RGBA, char rune, centerX, centerY int, col color.Color, size int) {
	// Very basic character rendering - just draw some simple shapes
	switch char {
	case '0':
		drawRect(img, centerX-size/4, centerY-size/2, size/2, size, col, false)
	case '1':
		drawRect(img, centerX, centerY-size/2, 4, size, col, true)
	case '2':
		drawRect(img, centerX-size/4, centerY-size/2, size/2, 8, col, true)
		drawRect(img, centerX-size/4, centerY, size/2, 8, col, true)
		drawRect(img, centerX-size/4, centerY+size/2-8, size/2, 8, col, true)
	case '3':
		drawRect(img, centerX-size/4, centerY-size/2, size/2, 8, col, true)
		drawRect(img, centerX-size/4, centerY, size/2, 8, col, true)
		drawRect(img, centerX-size/4, centerY+size/2-8, size/2, 8, col, true)
		drawRect(img, centerX+size/4-4, centerY-size/2, 4, size, col, true)
	case 'A', 'a':
		// Draw an 'A'
		drawRect(img, centerX-size/4, centerY-size/2, 4, size, col, true) // Left vertical
		drawRect(img, centerX+size/4, centerY-size/2, 4, size, col, true) // Right vertical
		drawRect(img, centerX-size/4, centerY-size/2, size/2, 4, col, true) // Top horizontal
		drawRect(img, centerX-size/4, centerY-4, size/2, 4, col, true)     // Middle horizontal
	default:
		// Draw a simple rectangle for unknown characters
		drawRect(img, centerX-size/4, centerY-size/4, size/2, size/2, col, true)
	}
}

// drawRect draws a rectangle (filled or outline)
func drawRect(img *image.RGBA, x, y, w, h int, col color.Color, filled bool) {
	bounds := img.Bounds()
	
	for py := y; py < y+h; py++ {
		for px := x; px < x+w; px++ {
			if px >= bounds.Min.X && px < bounds.Max.X && py >= bounds.Min.Y && py < bounds.Max.Y {
				if filled || px == x || px == x+w-1 || py == y || py == y+h-1 {
					img.Set(px, py, col)
				}
			}
		}
	}
}

// SaveImage saves an image to a PNG file (utility function)
func SaveImage(img image.Image, path string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	return png.Encode(file, img)
}