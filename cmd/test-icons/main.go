package main

import (
	"fmt"
	"log"

	"github.com/bryan/stream-controller-x/pkg/display"
)

func main() {
	fmt.Println("=== Icon System Test ===")
	fmt.Println()

	// Test glyph discovery
	glyphInfos, err := display.GetAllGlyphsWithInfo()
	if err != nil {
		log.Fatalf("Failed to load glyph info: %v", err)
	}

	fmt.Printf("Total glyphs processed: %d\n", len(glyphInfos))

	// Get available icons
	available := display.GetAvailableIcons()
	fmt.Printf("Icons with names: %d\n", len(available))
	fmt.Println()

	if len(available) == 0 {
		fmt.Println("⚠️  WARNING: No icons with friendly names found!")
		return
	}

	fmt.Println("Available icons (first 50):")
	for i, icon := range available {
		if i >= 50 {
			fmt.Printf("... and %d more\n", len(available)-50)
			break
		}
		fmt.Printf("%3d: %s\n", i+1, icon)
	}

	// Check for naming patterns
	fmt.Println()
	fmt.Println("=== Icon Name Analysis ===")
	patterns := make(map[string]int)
	for _, icon := range available {
		// Analyze naming patterns
		if len(icon) > 2 {
			prefix := icon[:3]
			if prefix == "nf-" {
				if len(icon) > 5 {
					prefix = icon[:6] // Get "nf-dev", "nf-fa", etc.
				}
			}
			patterns[prefix]++
		}
	}

	for pattern, count := range patterns {
		fmt.Printf("%s: %d icons\n", pattern, count)
	}

	// Test name lookup
	fmt.Println()
	fmt.Println("=== Testing Name Lookups ===")
	testNames := []string{"chrome", "folder", "github", "home", "settings", "cod-account", "fa-chrome", "md-folder"}
	for _, name := range testNames {
		unicode, err := display.GetIconUnicodeByName(name)
		if err != nil {
			fmt.Printf("❌ %s: not found\n", name)
		} else {
			fmt.Printf("✅ %s: found (%s)\n", name, unicode)
		}
	}

	fmt.Println()
	fmt.Println("=== Test Complete ===")
}