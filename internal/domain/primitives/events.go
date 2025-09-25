package primitives

import (
	"time"

	"github.com/bryan/stream-controller-x/pkg/config"
)

// DomainEvent represents a business event that occurred in the domain
type DomainEvent interface {
	Type() string
	Timestamp() time.Time
	AggregateID() string
}

// EventBus handles domain event publishing and subscription
type EventBus interface {
	Publish(event DomainEvent)
	Subscribe(eventType string, handler EventHandler)
	Unsubscribe(eventType string, handler EventHandler)
}

// EventHandler processes domain events
type EventHandler func(event DomainEvent)

// BaseEvent provides common event functionality
type BaseEvent struct {
	EventType   string    `json:"type"`
	EventTime   time.Time `json:"timestamp"`
	AggregateId string    `json:"aggregate_id"`
}

func (e BaseEvent) Type() string         { return e.EventType }
func (e BaseEvent) Timestamp() time.Time { return e.EventTime }
func (e BaseEvent) AggregateID() string  { return e.AggregateId }

func NewBaseEvent(eventType, aggregateID string) BaseEvent {
	return BaseEvent{
		EventType:   eventType,
		EventTime:   time.Now(),
		AggregateId: aggregateID,
	}
}

// =============================================================================
// CONFIG DOMAIN EVENTS
// =============================================================================

// ButtonConfiguredEvent fired when a button configuration is updated
type ButtonConfiguredEvent struct {
	BaseEvent
	PageID      string                `json:"page_id"`
	ButtonIndex int                   `json:"button_index"`
	OldConfig   *config.ButtonConfig  `json:"old_config,omitempty"`
	NewConfig   config.ButtonConfig   `json:"new_config"`
}

func NewButtonConfiguredEvent(pageID string, buttonIndex int, oldConfig *config.ButtonConfig, newConfig config.ButtonConfig) *ButtonConfiguredEvent {
	return &ButtonConfiguredEvent{
		BaseEvent:   NewBaseEvent("button.configured", pageID),
		PageID:      pageID,
		ButtonIndex: buttonIndex,
		OldConfig:   oldConfig,
		NewConfig:   newConfig,
	}
}

// ButtonDeletedEvent fired when a button configuration is deleted
type ButtonDeletedEvent struct {
	BaseEvent
	PageID      string               `json:"page_id"`
	ButtonIndex int                  `json:"button_index"`
	OldConfig   config.ButtonConfig  `json:"old_config"`
}

func NewButtonDeletedEvent(pageID string, buttonIndex int, oldConfig config.ButtonConfig) *ButtonDeletedEvent {
	return &ButtonDeletedEvent{
		BaseEvent:   NewBaseEvent("button.deleted", pageID),
		PageID:      pageID,
		ButtonIndex: buttonIndex,
		OldConfig:   oldConfig,
	}
}

// PageCreatedEvent fired when a new page is created
type PageCreatedEvent struct {
	BaseEvent
	Page config.PageLayout `json:"page"`
}

func NewPageCreatedEvent(page config.PageLayout) *PageCreatedEvent {
	return &PageCreatedEvent{
		BaseEvent: NewBaseEvent("page.created", page.Name),
		Page:      page,
	}
}

// PageDeletedEvent fired when a page is deleted
type PageDeletedEvent struct {
	BaseEvent
	PageID string              `json:"page_id"`
	Page   config.PageLayout   `json:"page"`
}

func NewPageDeletedEvent(pageID string, page config.PageLayout) *PageDeletedEvent {
	return &PageDeletedEvent{
		BaseEvent: NewBaseEvent("page.deleted", pageID),
		PageID:    pageID,
		Page:      page,
	}
}

// AppCreatedEvent fired when a new app is created
type AppCreatedEvent struct {
	BaseEvent
	App config.AppConfig `json:"app"`
}

func NewAppCreatedEvent(app config.AppConfig) *AppCreatedEvent {
	return &AppCreatedEvent{
		BaseEvent: NewBaseEvent("app.created", app.Name),
		App:       app,
	}
}

// ConfigSavedEvent fired when configuration is saved to disk
type ConfigSavedEvent struct {
	BaseEvent
	ConfigPath string `json:"config_path"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}

func NewConfigSavedEvent(configPath string, success bool, err error) *ConfigSavedEvent {
	event := &ConfigSavedEvent{
		BaseEvent:  NewBaseEvent("config.saved", configPath),
		ConfigPath: configPath,
		Success:    success,
	}
	if err != nil {
		event.Error = err.Error()
	}
	return event
}

// ConfigMigratedEvent fired when configuration is migrated from old location
type ConfigMigratedEvent struct {
	BaseEvent
	OldPath string `json:"old_path"`
	NewPath string `json:"new_path"`
}

func NewConfigMigratedEvent(oldPath, newPath string) *ConfigMigratedEvent {
	return &ConfigMigratedEvent{
		BaseEvent: NewBaseEvent("config.migrated", newPath),
		OldPath:   oldPath,
		NewPath:   newPath,
	}
}

// =============================================================================
// DEVICE DOMAIN EVENTS
// =============================================================================

// DeviceConnectedEvent fired when device is connected
type DeviceConnectedEvent struct {
	BaseEvent
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
}

func NewDeviceConnectedEvent(deviceID, deviceName string) *DeviceConnectedEvent {
	return &DeviceConnectedEvent{
		BaseEvent:  NewBaseEvent("device.connected", deviceID),
		DeviceID:   deviceID,
		DeviceName: deviceName,
	}
}

// DeviceDisconnectedEvent fired when device is disconnected
type DeviceDisconnectedEvent struct {
	BaseEvent
	DeviceID string `json:"device_id"`
	Reason   string `json:"reason,omitempty"`
}

func NewDeviceDisconnectedEvent(deviceID, reason string) *DeviceDisconnectedEvent {
	return &DeviceDisconnectedEvent{
		BaseEvent: NewBaseEvent("device.disconnected", deviceID),
		DeviceID:  deviceID,
		Reason:    reason,
	}
}

// ButtonPressedEvent fired when a physical button is pressed
type ButtonPressedEvent struct {
	BaseEvent
	DeviceID    string `json:"device_id"`
	ButtonIndex int    `json:"button_index"`
	Pressed     bool   `json:"pressed"`
}

func NewButtonPressedEvent(deviceID string, buttonIndex int, pressed bool) *ButtonPressedEvent {
	return &ButtonPressedEvent{
		BaseEvent:   NewBaseEvent("button.pressed", deviceID),
		DeviceID:    deviceID,
		ButtonIndex: buttonIndex,
		Pressed:     pressed,
	}
}

// DisplayUpdatedEvent fired when button display is updated
type DisplayUpdatedEvent struct {
	BaseEvent
	DeviceID    string `json:"device_id"`
	ButtonIndex int    `json:"button_index"`
	Success     bool   `json:"success"`
	Error       string `json:"error,omitempty"`
}

func NewDisplayUpdatedEvent(deviceID string, buttonIndex int, success bool, err error) *DisplayUpdatedEvent {
	event := &DisplayUpdatedEvent{
		BaseEvent:   NewBaseEvent("display.updated", deviceID),
		DeviceID:    deviceID,
		ButtonIndex: buttonIndex,
		Success:     success,
	}
	if err != nil {
		event.Error = err.Error()
	}
	return event
}