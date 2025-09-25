package device

import (
	"fmt"
	"sync"
	"time"

	domaindevice "github.com/bryan/stream-controller-x/internal/domain/device"
	"github.com/bryan/stream-controller-x/pkg/device"
)

// StreamControllerRepository implements DeviceRepository using the existing device package
type StreamControllerRepository struct {
	controller *device.Controller
	connected  bool
	mutex      sync.RWMutex

	// Button event handling
	buttonCallback func(domaindevice.ButtonEvent)
}

// NewStreamControllerRepository creates a new device repository
func NewStreamControllerRepository() *StreamControllerRepository {
	return &StreamControllerRepository{}
}

// Open connects to the Stream Controller device
func (r *StreamControllerRepository) Open() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.connected {
		return nil // Already connected
	}

	controller, err := device.New()
	if err != nil {
		return fmt.Errorf("failed to connect to device: %w", err)
	}

	r.controller = controller
	r.connected = true

	// Set up button event handling
	r.controller.OnButtonPress(func(buttonIndex int, pressed bool) {
		if r.buttonCallback != nil {
			event := domaindevice.ButtonEvent{
				DeviceID:    r.GetDeviceID(),
				ButtonIndex: buttonIndex,
				Pressed:     pressed,
				Timestamp:   time.Now(),
			}
			r.buttonCallback(event)
		}
	})

	return nil
}

// Close disconnects from the device
func (r *StreamControllerRepository) Close() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if !r.connected {
		return nil // Already disconnected
	}

	if r.controller != nil {
		if err := r.controller.Close(); err != nil {
			return fmt.Errorf("failed to close device: %w", err)
		}
	}

	r.controller = nil
	r.connected = false
	return nil
}

// IsOpen returns whether the device connection is open
func (r *StreamControllerRepository) IsOpen() bool {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return r.connected && r.controller != nil
}

// DrawButton draws data to a specific button
func (r *StreamControllerRepository) DrawButton(buttonIndex int, data []byte) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	// For now, we'll use the existing display methods
	// The data parameter would be used in a more sophisticated implementation
	// that accepts pre-rendered button images

	// This is a placeholder - in reality, we'd need to convert the data
	// to the appropriate format and draw it
	return fmt.Errorf("DrawButton not fully implemented - needs display data conversion")
}

// ClearButton clears a specific button
func (r *StreamControllerRepository) ClearButton(buttonIndex int) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	// Clear the button using the existing display system
	return r.controller.Display().ClearButton(buttonIndex)
}

// SetBrightness sets the device brightness
// Note: Brightness control not implemented in current device API
func (r *StreamControllerRepository) SetBrightness(level int) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	// TODO: Implement brightness control when device API supports it
	return fmt.Errorf("brightness control not implemented in device API")
}

// ReadButtonEvents reads pending button events (not needed with callback approach)
func (r *StreamControllerRepository) ReadButtonEvents() ([]domaindevice.ButtonEvent, error) {
	// Not used in callback-based approach
	return nil, nil
}

// SetButtonCallback sets the callback for button events
func (r *StreamControllerRepository) SetButtonCallback(callback func(domaindevice.ButtonEvent)) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.buttonCallback = callback
}

// GetDeviceID returns a unique device identifier
func (r *StreamControllerRepository) GetDeviceID() string {
	return "stream-controller-x-001" // Could be made more unique
}

// GetDeviceType returns the device type
func (r *StreamControllerRepository) GetDeviceType() string {
	return "Razer Stream Controller X"
}

// GetFirmwareVersion returns the firmware version
func (r *StreamControllerRepository) GetFirmwareVersion() string {
	// In a real implementation, this would query the device
	return "1.0.0"
}

// ============================================================================
// ENHANCED DISPLAY METHODS
// ============================================================================

// DrawButtonIcon draws an icon to a button using the existing display system
func (r *StreamControllerRepository) DrawButtonIcon(buttonIndex int, iconName string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	return r.controller.Display().DrawButtonIcon(buttonIndex, iconName)
}

// DrawButtonText draws text to a button using default colors
func (r *StreamControllerRepository) DrawButtonText(buttonIndex int, text string) error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	// Use the display package's text rendering with default options
	return r.controller.Display().DrawButtonTextWithOptions(buttonIndex, text, nil)
}

// ClearAllButtons clears all buttons
func (r *StreamControllerRepository) ClearAllButtons() error {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if !r.connected || r.controller == nil {
		return fmt.Errorf("device not connected")
	}

	return r.controller.Display().ClearAll()
}