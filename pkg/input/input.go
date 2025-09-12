package input

import (
	"fmt"
	"log"

	"github.com/sstallion/go-hid"
)

const (
	RazerVendorID       = 0x1532
	StreamControllerPID = 0x0d09
)

// Event represents an input event
type Event interface {
	Type() string
}

// ButtonEvent represents a button press/release
type ButtonEvent struct {
	Button  int
	Pressed bool
}

func (e *ButtonEvent) Type() string { return "button" }

// TouchEvent represents a touch event
type TouchEvent struct {
	X, Y int
}

func (e *TouchEvent) Type() string { return "touch" }

// Reader handles input from the Stream Controller
type Reader struct {
	device *hid.Device
	events chan Event
	done   chan bool
}

// Button mapping discovered through testing
var buttonNames = map[byte]int{
	0x1b: 0,   // Button 0
	0x1c: 1,   // Button 1
	0x1d: 2,   // Button 2
	0x1e: 3,   // Button 3
	0x1f: 4,   // Button 4
	0x20: 5,   // Button 5
	0x21: 6,   // Button 6
	0x22: 7,   // Button 7
	0x23: 8,   // Button 8
	0x24: 9,   // Button 9
	0x25: 10,  // Button 10
	0x26: 11,  // Button 11
	0x27: 12,  // Button 12
	0x28: 13,  // Button 13
	0x29: 14,  // Button 14
}

// New creates a new input Reader
func New() (*Reader, error) {
	if err := hid.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize HID library: %v", err)
	}

	var foundDevice *hid.DeviceInfo
	err := hid.Enumerate(RazerVendorID, StreamControllerPID, func(info *hid.DeviceInfo) error {
		if info.InterfaceNbr == 6 { // HID interface for buttons
			foundDevice = info
		}
		return nil
	})

	if err != nil {
		hid.Exit()
		return nil, fmt.Errorf("failed to enumerate devices: %v", err)
	}

	if foundDevice == nil {
		hid.Exit()
		return nil, fmt.Errorf("Stream Controller HID interface not found")
	}

	device, err := hid.OpenPath(foundDevice.Path)
	if err != nil {
		hid.Exit()
		return nil, fmt.Errorf("failed to open device: %v", err)
	}

	r := &Reader{
		device: device,
		events: make(chan Event, 100),
		done:   make(chan bool),
	}

	go r.readLoop()
	return r, nil
}

func (r *Reader) readLoop() {
	defer close(r.events)

	for {
		select {
		case <-r.done:
			return
		default:
			buf := make([]byte, 64)
			n, err := r.device.Read(buf)
			if err != nil {
				log.Printf("HID read error: %v", err)
				continue
			}

			if n > 0 {
				r.processInput(buf[:n])
			}
		}
	}
}

func (r *Reader) processInput(data []byte) {
	if len(data) < 3 {
		return
	}

	if data[0] != 0x02 {
		// Unknown message type
		return
	}

	buttonID := data[1]
	pressed := data[2] == 0x01

	buttonIndex, exists := buttonNames[buttonID]
	if !exists {
		// Unknown button, log it for discovery
		log.Printf("Unknown button ID: 0x%02x", buttonID)
		return
	}

	event := &ButtonEvent{
		Button:  buttonIndex,
		Pressed: pressed,
	}

	select {
	case r.events <- event:
	default:
		// Channel full, drop event
	}
}

// Events returns the channel for receiving input events
func (r *Reader) Events() <-chan Event {
	return r.events
}

// Close closes the input reader
func (r *Reader) Close() error {
	close(r.done)
	if r.device != nil {
		r.device.Close()
	}
	hid.Exit()
	return nil
}