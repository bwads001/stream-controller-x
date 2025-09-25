package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// MAIN ORCHESTRATOR
// =============================================================================

// Orchestrator coordinates all TUI components and manages application state
type Orchestrator struct {
	// Core systems
	components   *ComponentRegistry
	focusManager *FocusManager
	renderer     *ViewRenderer
	actionHandler *UserActionHandler
	
	// Application state
	config       *config.Config
	currentPage  *config.PageLayout
	initialized  bool
	quitting     bool
	
	// Display dimensions
	width  int
	height int
}

// NewOrchestrator creates a new TUI orchestrator
func NewOrchestrator(cfg *config.Config) *Orchestrator {
	o := &Orchestrator{
		config:      cfg,
		initialized: false,
		quitting:    false,
		width:       80,
		height:      24,
	}
	
	return o
}

// =============================================================================
// BUBBLETEA INTERFACE IMPLEMENTATION
// =============================================================================

// Init initializes the orchestrator (bubbletea interface)
func (o *Orchestrator) Init() tea.Cmd {
	// Initialize all systems
	o.components = NewComponentRegistry()
	o.focusManager = NewFocusManager()
	o.renderer = NewViewRenderer()
	o.actionHandler = NewUserActionHandler(o.components, o.focusManager, o.config)

	// Set up callback for page changes
	o.actionHandler.SetPageChangeCallback(o.SetCurrentPage)

	// Initialize components with default size
	o.components.Initialize(o.width, o.height)

	// Populate page list with config pages
	o.populatePageList()

	// Populate app list with config apps
	o.populateAppList()

	// Set up initial state
	if len(o.config.Pages) > 0 {
		o.currentPage = &o.config.Pages[0]
		o.components.GetButtonGrid().SetCurrentPage(o.currentPage)
	}
	
	// Start with page list focused
	o.focusManager.SetFocus(FocusPageList)
	
	o.initialized = true
	
	// Return any initialization commands
	return nil
}

// Update handles all application events (bubbletea interface)
func (o *Orchestrator) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if !o.initialized {
		return o, nil
	}
	
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return o.handleResize(msg.Width, msg.Height)
		
	case tea.KeyMsg:
		return o.handleKeyMessage(msg)
		
	case tea.QuitMsg:
		o.quitting = true
		return o, tea.Quit
	}
	
	// Route message to focused component
	currentFocus := o.focusManager.GetCurrentFocus()
	cmd := o.components.UpdateComponent(currentFocus, msg)
	
	return o, cmd
}

// View renders the current application state (bubbletea interface)
func (o *Orchestrator) View() string {
	if !o.initialized {
		return "Initializing..."
	}
	
	if o.quitting {
		return "Goodbye!\n"
	}
	
	// Render based on current navigation state
	return o.renderer.Render(o.components, o.focusManager, o.width, o.height)
}

// =============================================================================
// CONFIG POPULATION METHODS
// =============================================================================

// populatePageList loads pages from config into the page list
func (o *Orchestrator) populatePageList() {
	if o.config == nil {
		return
	}

	var items []list.Item
	for _, page := range o.config.Pages {
		item := PageItem{
			Name:        page.Name,
			Description: page.Description,
			ButtonCount: len(page.Buttons),
		}
		items = append(items, item)
	}

	o.components.UpdatePageList(items)
}

// populateAppList loads apps from config into the app list
func (o *Orchestrator) populateAppList() {
	if o.config == nil {
		return
	}

	var items []list.Item
	for _, app := range o.config.Apps {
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

// =============================================================================
// EVENT HANDLING
// =============================================================================

// handleResize updates component dimensions
func (o *Orchestrator) handleResize(width, height int) (tea.Model, tea.Cmd) {
	o.width = width
	o.height = height
	
	// Resize all components
	o.components.Resize(width, height)
	
	return o, nil
}

// handleKeyMessage processes keyboard input
func (o *Orchestrator) handleKeyMessage(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	
	// Global application keys
	switch key {
	case "ctrl+c", "q":
		if o.focusManager.GetCurrentFocus() == FocusHelp {
			// Exit help mode
			o.focusManager.SetFocus(FocusPageList)
			return o, nil
		}
		return o, tea.Quit
		
	case "?":
		// Toggle help
		if o.focusManager.GetCurrentFocus() == FocusHelp {
			o.focusManager.SetFocus(FocusPageList)
		} else {
			o.focusManager.SetFocus(FocusHelp)
		}
		return o, nil
	}
	
	// Route to action handler for component-specific logic
	cmd := o.actionHandler.HandleAction(msg)
	return o, cmd
}

// =============================================================================
// STATE MANAGEMENT
// =============================================================================

// SetCurrentPage updates the current page and refreshes button grid
func (o *Orchestrator) SetCurrentPage(page *config.PageLayout) {
	o.currentPage = page
	if o.initialized && o.components != nil {
		o.components.GetButtonGrid().SetCurrentPage(page)
	}
}

// GetCurrentPage returns the current page
func (o *Orchestrator) GetCurrentPage() *config.PageLayout {
	return o.currentPage
}

// GetConfig returns the application configuration
func (o *Orchestrator) GetConfig() *config.Config {
	return o.config
}

// SaveConfig saves the current configuration
func (o *Orchestrator) SaveConfig() error {
	return config.SaveConfig(o.config, config.GetConfigPath())
}

// IsInitialized returns whether the orchestrator is ready
func (o *Orchestrator) IsInitialized() bool {
	return o.initialized
}