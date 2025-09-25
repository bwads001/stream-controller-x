package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/bryan/stream-controller-x/pkg/device"
)

func main() {
	fmt.Println("🎨 Nerd Fonts Icon Demo")
	fmt.Println("=======================")

	// Create controller
	controller, err := device.New()
	if err != nil {
		log.Fatalf("Failed to create controller: %v", err)
	}
	defer controller.Close()

	// Define icons to display using CORRECT icon names
	icons := []struct {
		index     int
		icon      string
		bgColor   color.Color
		iconColor color.Color
	}{
		// Row 1 - Applications (using correct prefixed names)
		{0, "fa-chrome", color.RGBA{66, 133, 244, 255}, color.White},
		{1, "fa-firefox", color.RGBA{255, 100, 0, 255}, color.White},
		{2, "cod-terminal", color.RGBA{48, 48, 48, 255}, color.RGBA{0, 255, 0, 255}},
		{3, "md-folder", color.RGBA{255, 193, 7, 255}, color.Black},
		{4, "fa-spotify", color.RGBA{30, 215, 96, 255}, color.Black},

		// Row 2 - Media controls
		{5, "fa-play", color.RGBA{76, 175, 80, 255}, color.White},
		{6, "fa-pause", color.RGBA{255, 152, 0, 255}, color.White},
		{7, "fa-volume-up", color.RGBA{33, 150, 243, 255}, color.White},
		{8, "fa-volume-down", color.RGBA{156, 39, 176, 255}, color.White},
		{9, "fa-volume-mute", color.RGBA{158, 158, 158, 255}, color.White},

		// Row 3 - System
		{10, "fa-home", color.RGBA{96, 125, 139, 255}, color.White},
		{11, "md-settings", color.RGBA{78, 52, 46, 255}, color.White},
		{12, "fa-lock", color.RGBA{244, 67, 54, 255}, color.White},
		{13, "fa-github", color.RGBA{36, 41, 46, 255}, color.White},
		{14, "fa-power-off", color.RGBA{139, 0, 0, 255}, color.White},
	}

	// Draw all icons
	fmt.Println("🖼️  Drawing Nerd Font icons...")
	for _, btn := range icons {
		err := controller.Display().DrawButtonNerdFont(btn.index, btn.icon, btn.iconColor, btn.bgColor)
		if err != nil {
			fmt.Printf("❌ Failed to draw icon %s at button %d: %v\n", btn.icon, btn.index, err)
		} else {
			fmt.Printf("✅ Drew %s icon at button %d\n", btn.icon, btn.index)
		}
	}

	fmt.Println("\n✨ Icons displayed! Press Ctrl+C to exit")
	fmt.Println("\n📋 Note: This demo uses the actual available icon names:")
	fmt.Println("  - fa-* for Font Awesome icons (1,475 available)")
	fmt.Println("  - md-* for Material Design icons (6,880 available)")
	fmt.Println("  - cod-* for VS Code icons (438 available)")
	fmt.Println("  - Run 'go run ./cmd/test-icons' to see all available icons")

	// Keep running
	select {}
}