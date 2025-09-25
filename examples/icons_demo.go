package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bryan/stream-controller-x/pkg/device"
)

func main() {
	fmt.Println("🖼️ Stream Controller X - Icons & Text Demo")
	fmt.Println("==========================================")

	// Create controller
	controller, err := device.New()
	if err != nil {
		log.Fatalf("Failed to create controller: %v", err)
	}
	defer controller.Close()

	// Set up button press handler
	controller.OnButtonPress(func(button int, pressed bool) {
		if pressed {
			fmt.Printf("🟢 Button %d pressed!\n", button)
			// Flash button
			controller.Display().DrawButtonColor(button, color.White)
		} else {
			fmt.Printf("🔴 Button %d released!\n", button)
			// Redraw original content
			drawButtonContent(controller, button)
		}
	})

	fmt.Println("🎨 Drawing icons and text...")

	// Draw different content to each button
	for i := 0; i < 15; i++ {
		drawButtonContent(controller, i)
		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("\n✨ Demo ready! Press buttons to see them flash!")
	fmt.Println("Press Ctrl+C to exit")

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n👋 Clearing display and exiting...")
	controller.Display().ClearAll()
}

func drawButtonContent(controller *device.Controller, button int) {
	switch button {
	case 0:
		// Red square
		controller.Display().DrawButtonColor(button, color.RGBA{255, 0, 0, 255})
	case 1:
		// Text "1"
		controller.Display().DrawButtonText(button, "1", color.White, color.RGBA{0, 100, 0, 255})
	case 2:
		// Text "2"
		controller.Display().DrawButtonText(button, "2", color.White, color.RGBA{0, 0, 100, 255})
	case 3:
		// Text "A"
		controller.Display().DrawButtonText(button, "A", color.Yellow, color.RGBA{100, 0, 100, 255})
	case 4:
		// Simple pattern
		img := createPatternImage(96, 96)
		controller.Display().DrawButton(button, img)
	case 5:
		// Circle
		img := createCircleImage(96, 96, color.RGBA{255, 128, 0, 255})
		controller.Display().DrawButton(button, img)
	case 6:
		// Gradient
		img := createGradientImage(96, 96)
		controller.Display().DrawButton(button, img)
	case 7:
		// Checkerboard
		img := createCheckerboardImage(96, 96)
		controller.Display().DrawButton(button, img)
	case 8:
		// Text "8"
		controller.Display().DrawButtonText(button, "8", color.Black, color.White)
	case 9:
		// Border
		img := createBorderImage(96, 96, color.RGBA{255, 255, 0, 255})
		controller.Display().DrawButton(button, img)
	default:
		// Number text
		text := fmt.Sprintf("%d", button)
		controller.Display().DrawButtonText(button, text, color.White, color.RGBA{50, 50, 50, 255})
	}
}

// Create a simple pattern image
func createPatternImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Create diagonal stripes
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x+y)%20 < 10 {
				img.Set(x, y, color.RGBA{100, 150, 255, 255})
			} else {
				img.Set(x, y, color.RGBA{50, 50, 100, 255})
			}
		}
	}
	
	return img
}

// Create a circle image
func createCircleImage(width, height int, col color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Fill black background
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	
	centerX := width / 2
	centerY := height / 2
	radius := width / 3
	
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dx := x - centerX
			dy := y - centerY
			if dx*dx+dy*dy <= radius*radius {
				img.Set(x, y, col)
			}
		}
	}
	
	return img
}

// Create a gradient image
func createGradientImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8(255 * x / width)
			g := uint8(255 * y / height)
			b := uint8(128)
			img.Set(x, y, color.RGBA{r, g, b, 255})
		}
	}
	
	return img
}

// Create a checkerboard image
func createCheckerboardImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	squareSize := 12
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if (x/squareSize+y/squareSize)%2 == 0 {
				img.Set(x, y, color.White)
			} else {
				img.Set(x, y, color.Black)
			}
		}
	}
	
	return img
}

// Create a border image
func createBorderImage(width, height int, borderColor color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	
	// Fill black background
	draw.Draw(img, img.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)
	
	// Draw border (8 pixels thick)
	borderWidth := 8
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x < borderWidth || x >= width-borderWidth || 
			   y < borderWidth || y >= height-borderWidth {
				img.Set(x, y, borderColor)
			}
		}
	}
	
	return img
}