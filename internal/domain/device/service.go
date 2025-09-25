package device

import (
	"context"
	"time"

	"github.com/bryan/stream-controller-x/internal/domain/primitives"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// DeviceService defines the core business operations for device management
type DeviceService interface {
	// Device Control
	Connect(ctx context.Context) error
	Disconnect() error
	IsConnected() bool
	GetDeviceInfo() (*DeviceInfo, error)

	// Display Operations
	UpdateButtonDisplay(buttonIndex int, buttonConfig config.ButtonConfig) error
	ClearButton(buttonIndex int) error
	ClearAllButtons() error
	SetBrightness(level int) error
	GetBrightness() (int, error)

	// Button Events
	StartButtonListener(ctx context.Context) (<-chan ButtonEvent, error)
	StopButtonListener() error

	// Device Configuration
	UpdateDeviceSettings(settings DeviceSettings) error
	GetDeviceSettings() (*DeviceSettings, error)

	// Health Check
	Ping() error
	GetLastActivity() time.Time
}

// DeviceRepository defines the hardware abstraction layer
type DeviceRepository interface {
	// Low-level device operations
	Open() error
	Close() error
	IsOpen() bool

	// Display operations
	DrawButton(buttonIndex int, data []byte) error
	ClearButton(buttonIndex int) error
	SetBrightness(level int) error

	// Button monitoring
	ReadButtonEvents() ([]ButtonEvent, error)
	SetButtonCallback(callback func(ButtonEvent))

	// Device info
	GetDeviceID() string
	GetDeviceType() string
	GetFirmwareVersion() string
}

// DeviceInfo represents device information
type DeviceInfo struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Type            string    `json:"type"`
	FirmwareVersion string    `json:"firmware_version"`
	SerialNumber    string    `json:"serial_number"`
	Connected       bool      `json:"connected"`
	LastSeen        time.Time `json:"last_seen"`
	ButtonCount     int       `json:"button_count"`
	DisplaySize     Size      `json:"display_size"`
}

// Size represents display dimensions
type Size struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// DeviceSettings represents device configuration
type DeviceSettings struct {
	Brightness      int  `json:"brightness"`
	AutoSwitchApps  bool `json:"auto_switch_apps"`
	SleepTimeout    int  `json:"sleep_timeout_minutes"`
	AutoBrightness  bool `json:"auto_brightness"`
}

// ButtonEvent represents a button press/release event
type ButtonEvent struct {
	DeviceID    string    `json:"device_id"`
	ButtonIndex int       `json:"button_index"`
	Pressed     bool      `json:"pressed"`
	Timestamp   time.Time `json:"timestamp"`
}

// DeviceServiceImpl implements DeviceService
type DeviceServiceImpl struct {
	repository DeviceRepository
	eventBus   primitives.EventBus
	deviceInfo *DeviceInfo
	settings   *DeviceSettings
	connected  bool
	lastActivity time.Time

	// Button event handling
	buttonEventChan chan ButtonEvent
	stopChan        chan struct{}
}

// NewDeviceService creates a new device service
func NewDeviceService(repository DeviceRepository, eventBus primitives.EventBus) *DeviceServiceImpl {
	return &DeviceServiceImpl{
		repository:      repository,
		eventBus:        eventBus,
		buttonEventChan: make(chan ButtonEvent, 100), // Buffer for button events
		stopChan:        make(chan struct{}),
	}
}

// =============================================================================
// DEVICE CONTROL
// =============================================================================

func (s *DeviceServiceImpl) Connect(ctx context.Context) error {
	if s.connected {
		return nil // Already connected
	}

	if err := s.repository.Open(); err != nil {
		return primitives.NewDomainError("DEVICE_CONNECT_FAILED", "failed to connect to device", err)
	}

	// Initialize device info
	s.deviceInfo = &DeviceInfo{
		ID:              s.repository.GetDeviceID(),
		Name:            "Stream Controller X",
		Type:            s.repository.GetDeviceType(),
		FirmwareVersion: s.repository.GetFirmwareVersion(),
		Connected:       true,
		LastSeen:        time.Now(),
		ButtonCount:     15, // Stream Controller has 15 buttons
		DisplaySize:     Size{Width: 96, Height: 96}, // Each button is 96x96
	}

	// Initialize default settings
	s.settings = &DeviceSettings{
		Brightness:     50,
		AutoSwitchApps: false,
		SleepTimeout:   0, // No sleep
		AutoBrightness: false,
	}

	s.connected = true
	s.lastActivity = time.Now()

	// Set up button event monitoring
	s.repository.SetButtonCallback(func(event ButtonEvent) {
		s.lastActivity = time.Now()
		select {
		case s.buttonEventChan <- event:
		default:
			// Channel full, drop event (shouldn't happen with proper buffer size)
		}

		// Publish domain event
		if s.eventBus != nil {
			s.eventBus.Publish(primitives.NewButtonPressedEvent(s.deviceInfo.ID, event.ButtonIndex, event.Pressed))
		}
	})

	// Publish connection event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewDeviceConnectedEvent(s.deviceInfo.ID, s.deviceInfo.Name))
	}

	return nil
}

func (s *DeviceServiceImpl) Disconnect() error {
	if !s.connected {
		return nil // Already disconnected
	}

	// Stop button listener
	close(s.stopChan)

	// Close device
	if err := s.repository.Close(); err != nil {
		return primitives.NewDomainError("DEVICE_DISCONNECT_FAILED", "failed to disconnect from device", err)
	}

	s.connected = false

	// Publish disconnection event
	if s.eventBus != nil && s.deviceInfo != nil {
		s.eventBus.Publish(primitives.NewDeviceDisconnectedEvent(s.deviceInfo.ID, "user_requested"))
	}

	return nil
}

func (s *DeviceServiceImpl) IsConnected() bool {
	return s.connected && s.repository.IsOpen()
}

func (s *DeviceServiceImpl) GetDeviceInfo() (*DeviceInfo, error) {
	if !s.connected {
		return nil, primitives.ErrDeviceOffline
	}

	// Update last seen
	s.deviceInfo.LastSeen = s.lastActivity
	s.deviceInfo.Connected = s.IsConnected()

	return s.deviceInfo, nil
}

// =============================================================================
// DISPLAY OPERATIONS
// =============================================================================

func (s *DeviceServiceImpl) UpdateButtonDisplay(buttonIndex int, buttonConfig config.ButtonConfig) error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	// Validate button index
	if buttonIndex < 0 || buttonIndex >= s.deviceInfo.ButtonCount {
		return primitives.NewDomainError("INVALID_BUTTON_INDEX", "button index out of range", nil).
			WithDetail("buttonIndex", buttonIndex).
			WithDetail("maxButtons", s.deviceInfo.ButtonCount)
	}

	// Generate button display data based on configuration
	displayData, err := s.generateButtonDisplay(buttonConfig)
	if err != nil {
		return primitives.NewDomainError("DISPLAY_GENERATION_FAILED", "failed to generate button display", err).
			WithDetail("buttonIndex", buttonIndex).
			WithDetail("buttonType", buttonConfig.Type)
	}

	// Update hardware display
	err = s.repository.DrawButton(buttonIndex, displayData)

	// Publish event
	if s.eventBus != nil {
		s.eventBus.Publish(primitives.NewDisplayUpdatedEvent(s.deviceInfo.ID, buttonIndex, err == nil, err))
	}

	if err != nil {
		return primitives.NewDomainError("DISPLAY_UPDATE_FAILED", "failed to update button display", err).
			WithDetail("buttonIndex", buttonIndex)
	}

	s.lastActivity = time.Now()
	return nil
}

func (s *DeviceServiceImpl) ClearButton(buttonIndex int) error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	err := s.repository.ClearButton(buttonIndex)
	if err != nil {
		return primitives.NewDomainError("DISPLAY_CLEAR_FAILED", "failed to clear button", err).
			WithDetail("buttonIndex", buttonIndex)
	}

	s.lastActivity = time.Now()
	return nil
}

func (s *DeviceServiceImpl) ClearAllButtons() error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	for i := 0; i < s.deviceInfo.ButtonCount; i++ {
		if err := s.ClearButton(i); err != nil {
			return err // Error already wrapped
		}
	}

	return nil
}

func (s *DeviceServiceImpl) SetBrightness(level int) error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	if level < 0 || level > 100 {
		return primitives.NewDomainError("INVALID_BRIGHTNESS", "brightness must be between 0 and 100", nil).
			WithDetail("brightness", level)
	}

	err := s.repository.SetBrightness(level)
	if err != nil {
		return primitives.NewDomainError("BRIGHTNESS_UPDATE_FAILED", "failed to update brightness", err).
			WithDetail("brightness", level)
	}

	s.settings.Brightness = level
	s.lastActivity = time.Now()
	return nil
}

// =============================================================================
// BUTTON EVENTS
// =============================================================================

func (s *DeviceServiceImpl) StartButtonListener(ctx context.Context) (<-chan ButtonEvent, error) {
	if !s.connected {
		return nil, primitives.ErrDeviceOffline
	}

	// Return the existing channel - repository callback feeds it
	return s.buttonEventChan, nil
}

func (s *DeviceServiceImpl) StopButtonListener() error {
	// Button listener stops when device disconnects
	return nil
}

// =============================================================================
// HEALTH CHECK
// =============================================================================

func (s *DeviceServiceImpl) Ping() error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	if !s.repository.IsOpen() {
		s.connected = false
		return primitives.ErrDeviceOffline
	}

	return nil
}

func (s *DeviceServiceImpl) GetLastActivity() time.Time {
	return s.lastActivity
}

// =============================================================================
// PRIVATE METHODS
// =============================================================================

func (s *DeviceServiceImpl) generateButtonDisplay(buttonConfig config.ButtonConfig) ([]byte, error) {
	// This is a placeholder for the actual display generation logic
	// In the real implementation, this would use the display package
	// to render icons, text, colors, etc. into the button image format

	// For now, return empty data to satisfy the interface
	return make([]byte, 96*96*3), nil // RGB data for 96x96 display
}

// =============================================================================
// GETTERS
// =============================================================================

func (s *DeviceServiceImpl) GetBrightness() (int, error) {
	if !s.connected {
		return 0, primitives.ErrDeviceOffline
	}
	return s.settings.Brightness, nil
}

func (s *DeviceServiceImpl) UpdateDeviceSettings(settings DeviceSettings) error {
	if !s.connected {
		return primitives.ErrDeviceOffline
	}

	// Validate settings
	if settings.Brightness < 0 || settings.Brightness > 100 {
		return primitives.NewDomainError("INVALID_BRIGHTNESS", "brightness must be between 0 and 100", nil).
			WithDetail("brightness", settings.Brightness)
	}

	// Update brightness if changed
	if settings.Brightness != s.settings.Brightness {
		if err := s.SetBrightness(settings.Brightness); err != nil {
			return err
		}
	}

	s.settings = &settings
	return nil
}

func (s *DeviceServiceImpl) GetDeviceSettings() (*DeviceSettings, error) {
	if !s.connected {
		return nil, primitives.ErrDeviceOffline
	}
	return s.settings, nil
}