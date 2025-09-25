package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/bryan/stream-controller-x/pkg/device"
)

func main() {
	fmt.Println("📁 Stream Controller X - File Icons Demo")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("This demo loads PNG/JPEG/GIF files from ./assets/icons/")
	fmt.Println("Put your icon files there and they'll be displayed on buttons!")
	fmt.Println()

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
		}
	})

	// Look for icon files in assets/icons/
	iconsDir := "assets/icons"
	iconFiles := findIconFiles(iconsDir)
	
	fmt.Printf("Found %d icon files in %s/\n", len(iconFiles), iconsDir)

	if len(iconFiles) == 0 {
		fmt.Println("\n💡 No icon files found! Try creating some icons:")
		fmt.Println("   mkdir -p assets/icons")
		fmt.Println("   # Add some .png, .jpg, or .gif files there")
		fmt.Println()
		fmt.Println("For now, showing numbered buttons...")
		
		// Show numbered buttons instead
		for i := 0; i < 15; i++ {
			text := fmt.Sprintf("%d", i)
			colors := []color.Color{
				color.RGBA{255, 100, 100, 255},
				color.RGBA{100, 255, 100, 255},
				color.RGBA{100, 100, 255, 255},
			}
			bgColor := colors[i%len(colors)]
			controller.Display().DrawButtonText(i, text, color.White, bgColor)
			time.Sleep(100 * time.Millisecond)
		}
	} else {
		// Display found icons on buttons
		for i, iconFile := range iconFiles {
			if i >= 15 {
				break // Only 15 buttons available
			}
			
			fmt.Printf("Loading icon %d: %s\n", i, iconFile)
			err := controller.Display().DrawButtonIcon(i, iconFile)
			if err != nil {
				fmt.Printf("❌ Failed to load %s: %v\n", iconFile, err)
				// Fall back to colored button with filename
				controller.Display().DrawButtonText(i, fmt.Sprintf("%d", i), color.White, color.Red)
			} else {
				fmt.Printf("✅ Loaded %s on button %d\n", filepath.Base(iconFile), i)
			}
			time.Sleep(200 * time.Millisecond)
		}
		
		// Fill remaining buttons with numbers
		for i := len(iconFiles); i < 15; i++ {
			text := fmt.Sprintf("%d", i)
			controller.Display().DrawButtonText(i, text, color.White, color.RGBA{100, 100, 100, 255})
		}
	}

	fmt.Println("\n✨ Demo ready! Press buttons to see them respond!")
	fmt.Println("Press Ctrl+C to exit")

	// Wait for interrupt
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n👋 Clearing display and exiting...")
	controller.Display().ClearAll()
}

func findIconFiles(dir string) []string {
	var iconFiles []string
	
	// Check if directory exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return iconFiles
	}
	
	// Walk through directory looking for image files
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		
		if info.IsDir() {
			return nil
		}
		
		// Check for common image extensions
		ext := filepath.Ext(strings.ToLower(path))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".gif":
			iconFiles = append(iconFiles, path)
		}
		
		return nil
	})
	
	return iconFiles
}