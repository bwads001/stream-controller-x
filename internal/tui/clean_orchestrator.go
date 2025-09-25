package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
	pkgconfig "github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// CLEAN ORCHESTRATOR - DOMAIN-DRIVEN REPLACEMENT
// =============================================================================

// CleanOrchestrator coordinates all TUI components using clean architecture
type CleanOrchestrator struct {
	// Clean architecture services
	services      *TUIServices
	actionHandler *CleanActionHandler

	// Core TUI systems
	components   *ComponentRegistry
	focusManager *FocusManager
	renderer     *ViewRenderer

	// Application state
	currentPage  *pkgconfig.PageLayout
	initialized  bool
	quitting     bool

	// Display dimensions
	width  int
	height int
}

// NewCleanOrchestrator creates a new clean architecture orchestrator
func NewCleanOrchestrator(configPath string) (*CleanOrchestrator, error) {
	// Initialize clean architecture services
	services, err := NewTUIServices(configPath)
	if err != nil {
		return nil, err
	}

	o := &CleanOrchestrator{
		services:    services,
		initialized: false,
		quitting:    false,
		width:       80,
		height:      24,
	}

	return o, nil
}

// =============================================================================
// BUBBLETEA INTERFACE IMPLEMENTATION
// =============================================================================

// Init initializes the clean orchestrator
func (o *CleanOrchestrator) Init() tea.Cmd {
	// Initialize TUI systems
	o.components = NewComponentRegistry()
	o.focusManager = NewFocusManager()
	o.renderer = NewViewRenderer()

	// Initialize clean action handler with services
	o.actionHandler = NewCleanActionHandler(o.services, o.components, o.focusManager)

	// Initialize components with default size
	o.components.Initialize(o.width, o.height)

	// Populate UI lists from clean architecture services
	o.populatePageList()
	o.populateAppList()

	// Set up initial state
	config := o.services.GetConfig()
	if len(config.Pages) > 0 {
		o.currentPage = &config.Pages[0]
		o.components.GetButtonGrid().SetCurrentPage(o.currentPage)
		o.actionHandler.SetCurrentPage(o.currentPage)
	}

	// Start with page list focused
	o.focusManager.SetFocus(FocusPageList)

	o.initialized = true

	// Start listening for domain events
	return o.services.WaitForUIEvent()
}

// Update handles all application events using clean architecture
func (o *CleanOrchestrator) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !o.initialized {
		return o, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return o.handleResize(msg.Width, msg.Height)

	case tea.KeyMsg:
		return o.handleKeyMessage(msg)

	case UIEventMsg:
		return o.handleUIEvent(msg.Event)

	case tea.QuitMsg:
		o.quitting = true
		return o, tea.Quit
	}

	// Route message to focused component
	currentFocus := o.focusManager.GetCurrentFocus()
	cmd := o.components.UpdateComponent(currentFocus, msg)

	return o, cmd
}

// View renders the current application state
func (o *CleanOrchestrator) View() string {
	if !o.initialized {
		return "Initializing..."
	}

	if o.quitting {
		return "Goodbye!\n"
	}

	return o.renderer.Render(o.components, o.focusManager, o.width, o.height)
}

// =============================================================================
// EVENT HANDLING - CLEAN ARCHITECTURE VERSION
// =============================================================================

// handleResize updates component dimensions
func (o *CleanOrchestrator) handleResize(width, height int) (tea.Model, tea.Cmd) {
	o.width = width
	o.height = height

	o.components.Resize(width, height)

	return o, nil
}

// handleKeyMessage processes keyboard input using clean action handler
func (o *CleanOrchestrator) handleKeyMessage(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global application keys
	switch key {
	case "ctrl+c", "q":
		if o.focusManager.GetCurrentFocus() == FocusHelp {
			o.focusManager.SetFocus(FocusPageList)
			return o, nil
		}
		return o, tea.Quit

	case "?":
		if o.focusManager.GetCurrentFocus() == FocusHelp {
			o.focusManager.SetFocus(FocusPageList)
		} else {
			o.focusManager.SetFocus(FocusHelp)
		}
		return o, nil
	}

	// Route to clean action handler
	cmd := o.actionHandler.HandleAction(msg)

	// Continue listening for UI events
	return o, tea.Batch(cmd, o.services.WaitForUIEvent())
}

// handleUIEvent processes domain events that affect the UI
func (o *CleanOrchestrator) handleUIEvent(event UIEvent) (tea.Model, tea.Cmd) {
	switch ev := event.(type) {
	case UIConfigUpdatedEvent:
		// Configuration was updated - refresh UI
		if err := o.refreshUIFromServices(); err != nil {
			// TODO: Show error in UI
		}

	case UIErrorEvent:
		// TODO: Display error message in UI
		// For now, we'll ignore errors
		_ = ev
	}

	// Continue listening for UI events
	return o, o.services.WaitForUIEvent()
}

// =============================================================================
// CONFIG POPULATION - CLEAN ARCHITECTURE VERSION
// =============================================================================

// populatePageList loads pages from clean architecture services
func (o *CleanOrchestrator) populatePageList() {
	config := o.services.GetConfig()

	var items []list.Item
	for _, page := range config.Pages {
		item := PageItem{
			Name:        page.Name,
			Description: page.Description,
			ButtonCount: len(page.Buttons),
		}
		items = append(items, item)
	}

	o.components.UpdatePageList(items)
}

// populateAppList loads apps from clean architecture services
func (o *CleanOrchestrator) populateAppList() {
	config := o.services.GetConfig()

	var items []list.Item
	for _, app := range config.Apps {
		item := AppItem{
			Name:         app.Name,
			DetectWindow: app.DetectWindow,
			Activation:   app.Activation,
			ButtonCount:  len(app.Buttons),
		}
		items = append(items, item)
	}

	o.components.UpdateAppList(items)
}

// refreshUIFromServices refreshes all UI state from clean architecture services
func (o *CleanOrchestrator) refreshUIFromServices() error {
	// Refresh config from services
	if err := o.services.RefreshConfig(); err != nil {
		return err
	}

	// Repopulate lists
	o.populatePageList()
	o.populateAppList()

	// Update current page if it exists
	if o.currentPage != nil {
		config := o.services.GetConfig()

		// Find updated current page
		for _, page := range config.Pages {
			if page.Name == o.currentPage.Name {
				o.currentPage = &page
				o.components.GetButtonGrid().SetCurrentPage(o.currentPage)
				o.actionHandler.SetCurrentPage(o.currentPage)
				break
			}
		}

		// Check apps if not found in pages
		for _, app := range config.Apps {
			if app.Name == o.currentPage.Name {
				appPage := &pkgconfig.PageLayout{
					Name:        app.Name,
					Description: "App-specific buttons: " + app.Name,
					Buttons:     app.Buttons,
				}
				o.currentPage = appPage
				o.components.GetButtonGrid().SetCurrentPage(o.currentPage)
				o.actionHandler.SetCurrentPage(o.currentPage)
				break
			}
		}
	}

	return nil
}

// =============================================================================
// PUBLIC INTERFACE - CLEAN ARCHITECTURE VERSION
// =============================================================================

// GetCurrentPage returns the current page
func (o *CleanOrchestrator) GetCurrentPage() *pkgconfig.PageLayout {
	return o.currentPage
}

// GetConfig returns the configuration via clean architecture services
func (o *CleanOrchestrator) GetConfig() *pkgconfig.Config {
	return o.services.GetConfig()
}

// SaveConfig saves configuration via clean architecture services
func (o *CleanOrchestrator) SaveConfig() error {
	return o.services.SaveConfiguration()
}

// IsInitialized returns whether the orchestrator is ready
func (o *CleanOrchestrator) IsInitialized() bool {
	return o.initialized
}

// GetServices returns the clean architecture services (for advanced usage)
func (o *CleanOrchestrator) GetServices() *TUIServices {
	return o.services
}