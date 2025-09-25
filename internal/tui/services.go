package tui

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bryan/stream-controller-x/internal/application/commands"
	"github.com/bryan/stream-controller-x/internal/application/config"
	domainconfig "github.com/bryan/stream-controller-x/internal/domain/config"
	"github.com/bryan/stream-controller-x/internal/domain/primitives"
	infraconfig "github.com/bryan/stream-controller-x/internal/infrastructure/config"
	pkgconfig "github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// TUI SERVICES - CLEAN ARCHITECTURE INTEGRATION
// =============================================================================

// TUIServices provides clean architecture services for the TUI
type TUIServices struct {
	configApp    config.ConfigurationApp
	eventBus     primitives.EventBus
	config       *pkgconfig.Config
	uiEventChan  chan UIEvent
}

// UIEvent represents TUI-specific events that need UI updates
type UIEvent interface {
	Type() string
}

// UIConfigUpdatedEvent signals that config has been updated and UI needs refresh
type UIConfigUpdatedEvent struct {
	EventType   string
	UpdatedPage *pkgconfig.PageLayout
}

func (e UIConfigUpdatedEvent) Type() string { return e.EventType }

// UIErrorEvent signals that an error occurred and should be displayed
type UIErrorEvent struct {
	EventType string
	Error     error
	Message   string
}

func (e UIErrorEvent) Type() string { return e.EventType }

// NewTUIServices creates services with clean architecture wiring
func NewTUIServices(configPath string) (*TUIServices, error) {
	// Initialize infrastructure
	configRepo := infraconfig.NewFileConfigRepository()
	iconService := infraconfig.NewNerdFontIconService()
	eventBus := NewInMemoryEventBus()

	// Initialize domain services
	configService := domainconfig.NewConfigService(configRepo, iconService, eventBus, configPath)

	// Initialize application services
	commandExecutor := commands.NewCommandExecutor(eventBus)
	configApp := config.NewConfigurationApp(configService, commandExecutor)

	// Initialize and load configuration
	if err := configApp.Initialize(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to initialize configuration: %w", err)
	}

	// Get the loaded config for UI display
	pages, err := configApp.GetPages()
	if err != nil {
		return nil, fmt.Errorf("failed to get pages: %w", err)
	}

	apps, err := configApp.GetApps()
	if err != nil {
		return nil, fmt.Errorf("failed to get apps: %w", err)
	}

	// Create combined config for UI compatibility
	uiConfig := &pkgconfig.Config{
		Pages: pages,
		Apps:  apps,
		Device: pkgconfig.DeviceConfig{
			Brightness: 50, // Default
		},
	}

	services := &TUIServices{
		configApp:   configApp,
		eventBus:    eventBus,
		config:      uiConfig,
		uiEventChan: make(chan UIEvent, 100),
	}

	// Subscribe to domain events for UI updates
	services.setupEventSubscriptions()

	return services, nil
}

// setupEventSubscriptions subscribes to domain events and converts them to UI events
func (s *TUIServices) setupEventSubscriptions() {
	// Subscribe to button configuration events
	s.eventBus.Subscribe("button.configured", func(event primitives.DomainEvent) {
		if btnEvent, ok := event.(*primitives.ButtonConfiguredEvent); ok {
			// Refresh the affected page
			if page, err := s.configApp.GetPage(btnEvent.PageID); err == nil {
				s.uiEventChan <- UIConfigUpdatedEvent{
					EventType:   "ui.config.updated",
					UpdatedPage: page,
				}
			}
		}
	})

	// Subscribe to configuration save events
	s.eventBus.Subscribe("config.saved", func(event primitives.DomainEvent) {
		if saveEvent, ok := event.(*primitives.ConfigSavedEvent); ok {
			if !saveEvent.Success {
				s.uiEventChan <- UIErrorEvent{
					EventType: "ui.error",
					Error:     fmt.Errorf(saveEvent.Error),
					Message:   "Failed to save configuration",
				}
			}
		}
	})
}

// GetConfig returns the UI-compatible configuration
func (s *TUIServices) GetConfig() *pkgconfig.Config {
	return s.config
}

// GetConfigApp returns the configuration application service
func (s *TUIServices) GetConfigApp() config.ConfigurationApp {
	return s.configApp
}

// UpdateButton updates a button configuration using clean architecture
func (s *TUIServices) UpdateButton(pageID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error {
	return s.configApp.EditButton(pageID, buttonIndex, buttonConfig)
}

// UpdateAppButton updates an app button configuration
func (s *TUIServices) UpdateAppButton(appID string, buttonIndex int, buttonConfig pkgconfig.ButtonConfig) error {
	return s.configApp.EditAppButton(appID, buttonIndex, buttonConfig)
}

// SaveConfiguration saves the current configuration
func (s *TUIServices) SaveConfiguration() error {
	return s.configApp.Save()
}

// RefreshConfig reloads the configuration and updates UI state
func (s *TUIServices) RefreshConfig() error {
	// Get updated data
	pages, err := s.configApp.GetPages()
	if err != nil {
		return err
	}

	apps, err := s.configApp.GetApps()
	if err != nil {
		return err
	}

	// Update UI config
	s.config.Pages = pages
	s.config.Apps = apps

	return nil
}

// GetUIEvents returns a channel of UI events for the orchestrator to handle
func (s *TUIServices) GetUIEvents() <-chan UIEvent {
	return s.uiEventChan
}

// =============================================================================
// SIMPLE IN-MEMORY EVENT BUS
// =============================================================================

type InMemoryEventBus struct {
	handlers map[string][]primitives.EventHandler
}

func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]primitives.EventHandler),
	}
}

// Publish implements primitives.EventBus interface (for domain events)
func (bus *InMemoryEventBus) Publish(event primitives.DomainEvent) {
	if handlers, exists := bus.handlers[event.Type()]; exists {
		for _, handler := range handlers {
			go handler(event) // Handle asynchronously
		}
	}
}

func (bus *InMemoryEventBus) Subscribe(eventType string, handler primitives.EventHandler) {
	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

func (bus *InMemoryEventBus) Unsubscribe(eventType string, handler primitives.EventHandler) {
	// Simple implementation - not removing for now
}



// =============================================================================
// BUBBLE TEA COMMAND INTEGRATION
// =============================================================================

// UIEventMsg wraps UIEvent for Bubble Tea command system
type UIEventMsg struct {
	Event UIEvent
}

// ListenForUIEvents returns a Bubble Tea command that listens for UI events
func (s *TUIServices) ListenForUIEvents() tea.Cmd {
	return func() tea.Msg {
		event := <-s.uiEventChan
		return UIEventMsg{Event: event}
	}
}

// WaitForUIEvent returns a command that waits for the next UI event
func (s *TUIServices) WaitForUIEvent() tea.Cmd {
	return func() tea.Msg {
		select {
		case event := <-s.uiEventChan:
			return UIEventMsg{Event: event}
		default:
			return nil
		}
	}
}