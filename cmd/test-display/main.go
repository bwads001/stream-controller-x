package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/bryan/stream-controller-x/pkg/display"
)

func main() {
	fmt.Println("🔧 Stream Controller X - Display Test")
	fmt.Println("=====================================")
	fmt.Println()

	// Try to connect with verbose output
	fmt.Println("Connecting to /dev/ttyACM0...")
	disp, err := display.New("/dev/ttyACM0")
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer disp.Close()

	fmt.Println("\n🎨 Testing display with simple colors...")

	// Test 1: Draw red to button 0
	fmt.Println("\nTest 1: Drawing RED to button 0")
	err = disp.DrawButtonColor(0, color.RGBA{255, 0, 0, 255})
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}
	time.Sleep(1 * time.Second)

	// Test 2: Draw green to button 1
	fmt.Println("\nTest 2: Drawing GREEN to button 1")
	err = disp.DrawButtonColor(1, color.RGBA{0, 255, 0, 255})
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}
	time.Sleep(1 * time.Second)

	// Test 3: Draw blue to button 2
	fmt.Println("\nTest 3: Drawing BLUE to button 2")
	err = disp.DrawButtonColor(2, color.RGBA{0, 0, 255, 255})
	if err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}
	time.Sleep(1 * time.Second)

	// Test 4: Clear all
	fmt.Println("\nTest 4: Clearing all buttons")
	for i := 0; i < 15; i++ {
		disp.DrawButtonColor(i, color.Black)
	}
	fmt.Println("✅ Cleared")
	time.Sleep(1 * time.Second)

	// Test 5: Draw white to all
	fmt.Println("\nTest 5: Drawing WHITE to all buttons")
	for i := 0; i < 15; i++ {
		err = disp.DrawButtonColor(i, color.RGBA{255, 255, 255, 255})
		if err != nil {
			fmt.Printf("❌ Button %d failed: %v\n", i, err)
		} else {
			fmt.Printf("✅ Button %d\n", i)
		}
		time.Sleep(50 * time.Millisecond)
	}

	fmt.Println("\n🏁 Test complete!")
	fmt.Println("You should have seen:")
	fmt.Println("1. Red button 0")
	fmt.Println("2. Green button 1") 
	fmt.Println("3. Blue button 2")
	fmt.Println("4. All black")
	fmt.Println("5. All white")
}