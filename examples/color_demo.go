package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bryan/stream-controller-x/pkg/device"
)

func main() {
	fmt.Println("🎮 Stream Controller X - Color Demo")
	fmt.Println("===================================")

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
			// Flash the button white when pressed
			controller.Display().DrawButtonColor(button, color.White)
		} else {
			fmt.Printf("🔴 Button %d released!\n", button)
			// Return to original color
			colors := []color.Color{
				color.RGBA{255, 0, 0, 255},    // Red
				color.RGBA{0, 255, 0, 255},    // Green
				color.RGBA{0, 0, 255, 255},    // Blue
				color.RGBA{255, 255, 0, 255},  // Yellow
				color.RGBA{255, 0, 255, 255},  // Magenta
				color.RGBA{0, 255, 255, 255},  // Cyan
				color.RGBA{255, 128, 0, 255},  // Orange
				color.RGBA{128, 0, 255, 255},  // Purple
				color.RGBA{255, 255, 255, 255}, // White
				color.RGBA{128, 128, 128, 255}, // Gray
				color.RGBA{64, 64, 64, 255},   // Dark Gray
				color.RGBA{255, 192, 203, 255}, // Pink
				color.RGBA{165, 42, 42, 255},  // Brown
				color.RGBA{0, 128, 0, 255},    // Dark Green
				color.RGBA{0, 0, 128, 255},    // Navy
			}
			if button < len(colors) {
				controller.Display().DrawButtonColor(button, colors[button])
			}
		}
	})

	fmt.Println("🎨 Drawing rainbow buttons...")

	// Initial colors for each button
	colors := []color.Color{
		color.RGBA{255, 0, 0, 255},    // Red
		color.RGBA{0, 255, 0, 255},    // Green
		color.RGBA{0, 0, 255, 255},    // Blue
		color.RGBA{255, 255, 0, 255},  // Yellow
		color.RGBA{255, 0, 255, 255},  // Magenta
		color.RGBA{0, 255, 255, 255},  // Cyan
		color.RGBA{255, 128, 0, 255},  // Orange
		color.RGBA{128, 0, 255, 255},  // Purple
		color.RGBA{255, 255, 255, 255}, // White
		color.RGBA{128, 128, 128, 255}, // Gray
		color.RGBA{64, 64, 64, 255},   // Dark Gray
		color.RGBA{255, 192, 203, 255}, // Pink
		color.RGBA{165, 42, 42, 255},  // Brown
		color.RGBA{0, 128, 0, 255},    // Dark Green
		color.RGBA{0, 0, 128, 255},    // Navy
	}

	// Draw initial colors
	for i, c := range colors {
		fmt.Printf("Drawing button %d with color %v...\n", i, c)
		if err := controller.Display().DrawButtonColor(i, c); err != nil {
			fmt.Printf("❌ Failed to draw button %d: %v\n", i, err)
		} else {
			fmt.Printf("✅ Button %d drawn\n", i)
		}
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n✨ Demo ready! Press buttons to see them flash white!")
	fmt.Println("Press Ctrl+C to exit")

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n👋 Clearing display and exiting...")
	controller.Display().ClearAll()
	time.Sleep(100 * time.Millisecond) // Give time for clear to complete
}