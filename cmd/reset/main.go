package main

import (
	"fmt"
	"log"
	"time"

	"go.bug.st/serial"
)

func main() {
	fmt.Println("🔄 Stream Controller X - Reset Tool")
	fmt.Println("===================================")

	// Open serial port
	port, err := serial.Open("/dev/ttyACM0", &serial.Mode{BaudRate: 256000})
	if err != nil {
		log.Fatalf("Failed to open port: %v", err)
	}
	defer port.Close()

	// Send reset command directly (no handshake)
	// WebSocket frame: 0x82 + length + [length, command, tid, data]
	resetCmd := []byte{
		0x82, 0x83, // WebSocket header (3 bytes payload)
		0x03,       // Message length
		0x06,       // CMD_RESET
		0x01,       // Transaction ID
	}

	fmt.Println("📤 Sending reset command...")
	if _, err := port.Write(resetCmd); err != nil {
		log.Fatalf("Failed to send reset: %v", err)
	}

	time.Sleep(500 * time.Millisecond)
	fmt.Println("✅ Reset command sent!")
	fmt.Println("Device should be ready for new connection.")
}