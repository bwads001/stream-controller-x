package device

import (
	"fmt"
	"sync"

	"github.com/bryan/stream-controller-x/pkg/display"
	"github.com/bryan/stream-controller-x/pkg/input"
)

// Controller represents a Razer Stream Controller device
type Controller struct {
	display *display.Display
	input   *input.Reader
	mu      sync.Mutex
	
	// Device info
	Serial   string
	Firmware string
	
	// Callbacks
	onButtonPress   func(button int, pressed bool)
	onButtonTouch   func(x, y int)
}

// New creates a new Controller instance
func New() (*Controller, error) {
	// Initialize display connection
	disp, err := display.New("/dev/ttyACM0")
	if err != nil {
		return nil, fmt.Errorf("failed to initialize display: %w", err)
	}
	
	// Initialize input reader
	inp, err := input.New()
	if err != nil {
		disp.Close()
		return nil, fmt.Errorf("failed to initialize input: %w", err)
	}
	
	c := &Controller{
		display: disp,
		input:   inp,
	}
	
	// Start input monitoring
	go c.monitorInput()
	
	return c, nil
}

// monitorInput handles input events in background
func (c *Controller) monitorInput() {
	events := c.input.Events()
	for event := range events {
		switch e := event.(type) {
		case *input.ButtonEvent:
			if c.onButtonPress != nil {
				c.onButtonPress(e.Button, e.Pressed)
			}
		case *input.TouchEvent:
			if c.onButtonTouch != nil {
				c.onButtonTouch(e.X, e.Y)
			}
		}
	}
}

// Display returns the display interface
func (c *Controller) Display() *display.Display {
	return c.display
}

// OnButtonPress sets the button press callback
func (c *Controller) OnButtonPress(callback func(button int, pressed bool)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onButtonPress = callback
}

// OnButtonTouch sets the touch callback
func (c *Controller) OnButtonTouch(callback func(x, y int)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onButtonTouch = callback
}

// Close closes all connections
func (c *Controller) Close() error {
	if err := c.input.Close(); err != nil {
		return err
	}
	return c.display.Close()
}