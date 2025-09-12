package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sstallion/go-hid"
)

const (
	RazerVendorID       = 0x1532
	StreamControllerPID = 0x0d09
)

func main() {
	fmt.Println("🔍 Stream Controller X - Button Discovery Tool")
	fmt.Println("==============================================")
	fmt.Println()
	fmt.Println("Press each button on your Stream Controller to discover its ID.")
	fmt.Println("The buttons should be numbered like this:")
	fmt.Println()
	fmt.Println("  [0]  [1]  [2]  [3]  [4]")
	fmt.Println("  [5]  [6]  [7]  [8]  [9]")
	fmt.Println("  [10] [11] [12] [13] [14]")
	fmt.Println()
	fmt.Println("Press Ctrl+C to exit")
	fmt.Println()

	// Initialize HID
	if err := hid.Init(); err != nil {
		log.Fatalf("Failed to initialize HID: %v", err)
	}
	defer hid.Exit()

	// Find device
	var foundDevice *hid.DeviceInfo
	err := hid.Enumerate(RazerVendorID, StreamControllerPID, func(info *hid.DeviceInfo) error {
		if info.InterfaceNbr == 6 { // HID interface
			foundDevice = info
			fmt.Printf("Found device on interface %d\n", info.InterfaceNbr)
		}
		return nil
	})

	if err != nil {
		log.Fatalf("Failed to enumerate devices: %v", err)
	}

	if foundDevice == nil {
		log.Fatal("Stream Controller HID interface not found")
	}

	// Open device
	device, err := hid.OpenPath(foundDevice.Path)
	if err != nil {
		log.Fatalf("Failed to open device: %v", err)
	}
	defer device.Close()

	// Track discovered buttons
	discovered := make(map[byte]bool)
	buttonMap := make(map[byte]string)

	fmt.Println("\n📊 Listening for button presses...\n")

	// Set up signal handler
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Read loop
	go func() {
		for {
			buf := make([]byte, 64)
			n, err := device.Read(buf)
			if err != nil {
				continue
			}

			if n >= 3 && buf[0] == 0x02 {
				buttonID := buf[1]
				isPressed := buf[2] == 0x01

				if isPressed {
					if !discovered[buttonID] {
						discovered[buttonID] = true
						fmt.Printf("🆕 NEW BUTTON DISCOVERED!\n")
						fmt.Printf("   Button ID: 0x%02x (decimal: %d)\n", buttonID, buttonID)
						fmt.Printf("   Total discovered: %d/15\n", len(discovered))
						
						// Ask user which physical button this is
						fmt.Print("   Which button number did you press (0-14)? ")
						var buttonNum int
						fmt.Scanln(&buttonNum)
						buttonMap[buttonID] = fmt.Sprintf("Button %d", buttonNum)
						fmt.Printf("   Mapped 0x%02x -> Button %d\n\n", buttonID, buttonNum)
					} else {
						name := buttonMap[buttonID]
						if name == "" {
							name = fmt.Sprintf("0x%02x", buttonID)
						}
						fmt.Printf("✅ %s pressed (ID: 0x%02x)\n", name, buttonID)
					}
				}
			}
		}
	}()

	// Wait for interrupt
	<-sigChan

	fmt.Println("\n\n📋 DISCOVERED BUTTON MAPPING:")
	fmt.Println("================================")
	fmt.Println("// Add this to pkg/input/input.go:")
	fmt.Println("var buttonNames = map[byte]int{")
	
	// Sort and print the mapping
	for id, name := range buttonMap {
		var num int
		fmt.Sscanf(name, "Button %d", &num)
		fmt.Printf("\t0x%02x: %d,  // %s\n", id, num, name)
	}
	fmt.Println("}")
}