package display

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"go.bug.st/serial"
)

const (
	BAUD_RATE  = 256000
	MAGIC_BYTE = 0x82

	WS_UPGRADE_HEADER = `GET /index.html
HTTP/1.1
Connection: Upgrade
Upgrade: websocket
Sec-WebSocket-Key: 123abc

`
	WS_UPGRADE_RESPONSE = "HTTP/1.1"

	// Commands
	CMD_FRAMEBUFF = 0x10
	CMD_DRAW      = 0x0f
	CMD_RESET     = 0x06
	CMD_VERSION   = 0x07

	// Display constants
	BUTTON_SIZE = 96
	COLUMNS     = 5
	ROWS        = 3
	DISPLAY_W   = 480
	DISPLAY_H   = 288
)

var DISPLAY_ID = []byte{0x00, 0x4d}

// Display handles communication with the Stream Controller display
type Display struct {
	port          serial.Port
	transactionID byte
}

// New creates a new Display instance
func New(devicePath string) (*Display, error) {
	mode := &serial.Mode{
		BaudRate: BAUD_RATE,
	}

	port, err := serial.Open(devicePath, mode)
	if err != nil {
		return nil, fmt.Errorf("failed to open serial port: %v", err)
	}

	d := &Display{
		port:          port,
		transactionID: 1,
	}

	// Always send a reset first to ensure clean state
	fmt.Println("🔄 Resetting device to clean state...")
	d.softReset()
	time.Sleep(200 * time.Millisecond)

	// Try to establish connection
	fmt.Println("📡 Attempting WebSocket handshake...")
	if err := d.handshake(); err != nil {
		// Handshake failed, device might already be in WebSocket mode
		fmt.Printf("⚠️ Handshake failed (%v), assuming already connected\n", err)
		
		// Test if we can communicate anyway
		if err := d.testConnection(); err != nil {
			fmt.Printf("❌ Cannot communicate with device: %v\n", err)
		} else {
			fmt.Println("✅ Device responding, continuing...")
		}
	} else {
		fmt.Println("✅ Handshake successful!")
	}

	return d, nil
}

// softReset sends a reset-like sequence to clear any existing connection
func (d *Display) softReset() {
	// Send WebSocket close frame
	closeFrame := []byte{0x88, 0x80, 0x00, 0x00, 0x00, 0x00}
	d.port.Write(closeFrame) // Ignore error
	
	// Send reset command (even if not in WebSocket mode yet)
	resetCmd := []byte{
		0x82, 0x83, // WebSocket header
		0x03,       // Message length  
		0x06,       // CMD_RESET
		0x01,       // Transaction ID
	}
	d.port.Write(resetCmd) // Ignore error
	
	// Clear any pending data
	buf := make([]byte, 1024)
	d.port.SetReadTimeout(50 * time.Millisecond)
	d.port.Read(buf) // Ignore error, just clearing
	d.port.SetReadTimeout(0)
}

func (d *Display) testConnection() error {
	// Try sending a version command to see if we get a response
	d.port.SetReadTimeout(200 * time.Millisecond)
	defer d.port.SetReadTimeout(0)
	
	// First, flush any pending data
	buf := make([]byte, 1024)
	d.port.Read(buf) // Ignore error, just clearing buffer
	
	// Send version command directly
	testCmd := []byte{
		0x82, 0x83, // WebSocket header
		0x03,       // Message length
		0x07,       // CMD_VERSION
		0x01,       // Transaction ID
	}
	
	if _, err := d.port.Write(testCmd); err != nil {
		return fmt.Errorf("write failed: %v", err)
	}
	
	// Try to read response
	n, err := d.port.Read(buf)
	if err != nil {
		// Timeout means no WebSocket connection yet
		return fmt.Errorf("no response: %v", err)
	}
	
	if n > 0 {
		// Got a response, we're connected
		return nil
	}
	
	return fmt.Errorf("no data")
}

func (d *Display) handshake() error {
	// Send WebSocket upgrade request
	_, err := d.port.Write([]byte(WS_UPGRADE_HEADER))
	if err != nil {
		return fmt.Errorf("failed to send handshake: %v", err)
	}

	// Very short timeout for handshake response
	d.port.SetReadTimeout(500 * time.Millisecond)
	defer d.port.SetReadTimeout(0)

	reader := bufio.NewReader(d.port)
	response, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("no handshake response (timeout)")
	}

	if !strings.HasPrefix(response, WS_UPGRADE_RESPONSE) {
		return fmt.Errorf("invalid handshake response")
	}

	return nil
}

func (d *Display) sendMessage(command byte, data []byte) error {
	d.transactionID++
	if d.transactionID == 0 {
		d.transactionID = 1
	}

	// Create inner message: [length, command, transactionID, data...]
	innerMsg := make([]byte, 3+len(data))
	innerMsg[0] = byte(min(3+len(data), 0xff))
	innerMsg[1] = command
	innerMsg[2] = d.transactionID
	if data != nil {
		copy(innerMsg[3:], data)
	}

	// Wrap in WebSocket frame
	var wsHeader []byte
	if len(innerMsg) > 0xff {
		wsHeader = make([]byte, 14)
		wsHeader[0] = MAGIC_BYTE
		wsHeader[1] = 0xff
		binary.BigEndian.PutUint32(wsHeader[6:], uint32(len(innerMsg)))
	} else {
		wsHeader = make([]byte, 6)
		wsHeader[0] = MAGIC_BYTE
		wsHeader[1] = 0x80 + byte(len(innerMsg))
	}

	// Send WebSocket header then inner message
	if _, err := d.port.Write(wsHeader); err != nil {
		return fmt.Errorf("failed to write header: %v", err)
	}

	if _, err := d.port.Write(innerMsg); err != nil {
		return fmt.Errorf("failed to write data: %v", err)
	}

	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// DrawButton draws content to a specific button (0-14)
func (d *Display) DrawButton(buttonIndex int, img image.Image) error {
	if buttonIndex < 0 || buttonIndex >= COLUMNS*ROWS {
		return fmt.Errorf("invalid button index: %d", buttonIndex)
	}

	x := (buttonIndex % COLUMNS) * BUTTON_SIZE
	y := (buttonIndex / COLUMNS) * BUTTON_SIZE

	buffer := imageToRGB565(img, BUTTON_SIZE, BUTTON_SIZE)
	return d.drawBuffer(x, y, BUTTON_SIZE, BUTTON_SIZE, buffer)
}

// DrawButtonColor draws a solid color to a button
func (d *Display) DrawButtonColor(buttonIndex int, c color.Color) error {
	if buttonIndex < 0 || buttonIndex >= COLUMNS*ROWS {
		return fmt.Errorf("invalid button index: %d", buttonIndex)
	}

	x := (buttonIndex % COLUMNS) * BUTTON_SIZE
	y := (buttonIndex / COLUMNS) * BUTTON_SIZE

	buffer := createSolidColorBuffer(BUTTON_SIZE, BUTTON_SIZE, c)
	return d.drawBuffer(x, y, BUTTON_SIZE, BUTTON_SIZE, buffer)
}

// ClearButton clears a button (sets to black)
func (d *Display) ClearButton(buttonIndex int) error {
	return d.DrawButtonColor(buttonIndex, color.Black)
}

// ClearAll clears all buttons
func (d *Display) ClearAll() error {
	for i := 0; i < COLUMNS*ROWS; i++ {
		if err := d.ClearButton(i); err != nil {
			return err
		}
	}
	return nil
}

func (d *Display) drawBuffer(x, y, width, height int, buffer []byte) error {
	expectedSize := width * height * 2
	if len(buffer) != expectedSize {
		return fmt.Errorf("buffer size mismatch: expected %d, got %d", expectedSize, len(buffer))
	}

	// Create header with x/y/width/height
	header := make([]byte, 8)
	binary.BigEndian.PutUint16(header[0:], uint16(x))
	binary.BigEndian.PutUint16(header[2:], uint16(y))
	binary.BigEndian.PutUint16(header[4:], uint16(width))
	binary.BigEndian.PutUint16(header[6:], uint16(height))

	// Combine: display ID + header + buffer
	message := bytes.NewBuffer(nil)
	message.Write(DISPLAY_ID)
	message.Write(header)
	message.Write(buffer)

	// Send framebuffer command
	if err := d.sendMessage(CMD_FRAMEBUFF, message.Bytes()); err != nil {
		return err
	}

	// Small delay then refresh
	time.Sleep(5 * time.Millisecond)
	return d.refresh()
}

func (d *Display) refresh() error {
	return d.sendMessage(CMD_DRAW, DISPLAY_ID)
}

// Reset resets the display
func (d *Display) Reset() error {
	return d.sendMessage(CMD_RESET, nil)
}

func (d *Display) Close() error {
	// Send WebSocket close frame
	closeFrame := []byte{0x88, 0x80, 0x00, 0x00, 0x00, 0x00}
	d.port.Write(closeFrame) // Ignore error
	
	// Send reset to put device back in clean state
	d.sendMessage(CMD_RESET, nil) // Ignore error
	
	// Small delay to let device process
	time.Sleep(100 * time.Millisecond)
	
	// Close the serial port
	return d.port.Close()
}

// Helper functions

func colorToRGB565(c color.Color) uint16 {
	r, g, b, _ := c.RGBA()
	r8 := uint16(r >> 8)
	g8 := uint16(g >> 8)
	b8 := uint16(b >> 8)

	r5 := (r8 >> 3) & 0x1F
	g6 := (g8 >> 2) & 0x3F
	b5 := (b8 >> 3) & 0x1F

	return (b5 << 11) | (g6 << 5) | r5
}

func createSolidColorBuffer(width, height int, c color.Color) []byte {
	pixelCount := width * height
	buffer := make([]byte, pixelCount*2)

	rgb565 := colorToRGB565(c)

	for i := 0; i < pixelCount; i++ {
		buffer[i*2] = byte(rgb565 & 0xFF)
		buffer[i*2+1] = byte(rgb565 >> 8)
	}

	return buffer
}

func imageToRGB565(img image.Image, width, height int) []byte {
	buffer := make([]byte, width*height*2)
	bounds := img.Bounds()

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var c color.Color
			if x < bounds.Max.X && y < bounds.Max.Y {
				c = img.At(x, y)
			} else {
				c = color.Black
			}

			rgb565 := colorToRGB565(c)
			idx := (y*width + x) * 2
			buffer[idx] = byte(rgb565 & 0xFF)
			buffer[idx+1] = byte(rgb565 >> 8)
		}
	}

	return buffer
}