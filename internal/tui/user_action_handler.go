package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// USER ACTION HANDLER
// =============================================================================

// UserActionHandler processes user interactions and coordinates component actions
type UserActionHandler struct {
	components   *ComponentRegistry
	focusManager *FocusManager
	config       *config.Config
	setCurrentPageFunc func(*config.PageLayout) // Callback to orchestrator
}

// NewUserActionHandler creates a new user action handler
func NewUserActionHandler(components *ComponentRegistry, focusManager *FocusManager, cfg *config.Config) *UserActionHandler {
	return &UserActionHandler{
		components:   components,
		focusManager: focusManager,
		config:       cfg,
	}
}

// SetPageChangeCallback sets the callback for changing pages
func (h *UserActionHandler) SetPageChangeCallback(callback func(*config.PageLayout)) {
	h.setCurrentPageFunc = callback
}

// =============================================================================
// ACTION HANDLING
// =============================================================================

// HandleAction processes user actions based on current focus and key input
func (h *UserActionHandler) HandleAction(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	currentFocus := h.focusManager.GetCurrentFocus()
	
	switch key {
	case "tab":
		return h.handleTabNavigation()
		
	case "shift+tab":
		return h.handleShiftTabNavigation()
		
	case "enter":
		return h.handleEnterAction(currentFocus)
		
	case "esc":
		return h.handleEscapeAction(currentFocus)
		
	default:
		// Route to focused component for specific key handling
		return h.components.UpdateComponent(currentFocus, msg)
	}
}

// =============================================================================
// NAVIGATION ACTIONS
// =============================================================================

// handleTabNavigation cycles focus forward through sidebar components only
func (h *UserActionHandler) handleTabNavigation() tea.Cmd {
	h.focusManager.NavigateNext()
	return nil
}

// handleShiftTabNavigation cycles focus backward through sidebar components only
func (h *UserActionHandler) handleShiftTabNavigation() tea.Cmd {
	h.focusManager.NavigatePrevious()
	return nil
}

// =============================================================================
// INTERACTION ACTIONS
// =============================================================================

// handleEnterAction processes Enter key based on current focus
func (h *UserActionHandler) handleEnterAction(currentFocus FocusArea) tea.Cmd {
	switch currentFocus {
	case FocusPageList:
		return h.handlePageSelection()

	case FocusAppList:
		return h.handleAppSelection()

	case FocusButtonGrid:
		return h.handleButtonEdit()

	case FocusButtonDetails:
		return h.handleButtonEdit()

	default:
		// Let component handle Enter
		return nil
	}
}

// handleEscapeAction processes Escape key based on current focus
func (h *UserActionHandler) handleEscapeAction(currentFocus FocusArea) tea.Cmd {
	switch currentFocus {
	case FocusForm:
		// Exit button editing and return to button grid
		h.focusManager.FocusButtonGrid()
		return nil

	case FocusButtonGrid, FocusButtonDetails:
		// Return focus to sidebar (page list)
		h.focusManager.SetFocus(FocusPageList)
		return nil
		
	default:
		// No specific escape action
		return nil
	}
}

// =============================================================================
// SPECIFIC ACTIONS
// =============================================================================

// handlePageSelection processes page list selection
func (h *UserActionHandler) handlePageSelection() tea.Cmd {
	pageList := h.components.GetPageList()

	// Get selected page index
	selectedIndex := pageList.Index()

	// Switch to selected page using callback
	if h.setCurrentPageFunc != nil && selectedIndex < len(h.config.Pages) {
		selectedPage := &h.config.Pages[selectedIndex]
		h.setCurrentPageFunc(selectedPage)
	}

	// Switch focus to button grid after page selection
	h.focusManager.FocusButtonGrid()

	return nil
}

// handleAppSelection processes app list selection
func (h *UserActionHandler) handleAppSelection() tea.Cmd {
	appList := h.components.GetAppList()

	// Get selected app index
	selectedIndex := appList.Index()

	// Create a virtual page from app configuration
	if selectedIndex < len(h.config.Apps) {
		selectedApp := &h.config.Apps[selectedIndex]

		// Create a page layout from app buttons
		appPage := &config.PageLayout{
			Name:        selectedApp.Name,
			Description: "App-specific buttons: " + selectedApp.Name,
			Buttons:     selectedApp.Buttons,
		}

		// Switch to app page using callback
		if h.setCurrentPageFunc != nil {
			h.setCurrentPageFunc(appPage)
		}
	}

	// Switch focus to button grid after app selection
	h.focusManager.FocusButtonGrid()

	return nil
}

// handleButtonEdit opens button editing form
func (h *UserActionHandler) handleButtonEdit() tea.Cmd {
	buttonGrid := h.components.GetButtonGrid()
	if buttonGrid == nil {
		return nil
	}
	
	// Get selected button index
	selectedIndex := buttonGrid.GetSelectedIndex()
	
	// Get existing button configuration if it exists
	var existingConfig *config.ButtonConfig
	if currentPage := buttonGrid.GetCurrentPage(); currentPage != nil {
		if cfg, exists := currentPage.Buttons[selectedIndex]; exists {
			existingConfig = &cfg
		}
	}

	// Start button editing
	buttonForm := h.components.GetButtonForm()
	if buttonForm != nil {
		// Set up form with button data and submission callback
		buttonForm.StartEdit(selectedIndex, existingConfig, h.onButtonSubmit)
	}
	
	// Switch to button editing focus
	h.focusManager.SetFocus(FocusForm)
	
	return nil
}

// =============================================================================
// FORM CALLBACKS
// =============================================================================

// onButtonSubmit handles button form submission
func (h *UserActionHandler) onButtonSubmit(buttonIndex int, values map[string]string) {
	// Convert form values to ButtonConfig
	buttonConfig := config.ButtonConfig{
		Type:       values["type"],
		Label:      values["label"],
		Icon:       values["icon"],
		URL:        values["url"],
		Command:    values["command"],
		Keys:       values["keys"],
		Path:       values["path"],
		Format:     values["format"],
	}
	
	// Parse args if provided
	if argsStr := values["args"]; argsStr != "" {
		buttonConfig.Args = strings.Fields(argsStr)
	}
	
	// Set default colors if not specified
	if buttonConfig.BgColor.R == 0 && buttonConfig.BgColor.G == 0 && buttonConfig.BgColor.B == 0 {
		buttonConfig.BgColor = config.ColorRGBA{R: 50, G: 50, B: 50, A: 255}
	}
	if buttonConfig.TextColor.R == 0 && buttonConfig.TextColor.G == 0 && buttonConfig.TextColor.B == 0 {
		buttonConfig.TextColor = config.ColorRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	
	// Update button configuration in current page
	if err := h.updateButtonInConfig(buttonIndex, &buttonConfig); err != nil {
		// Handle error - could show error message in UI
		return
	}

	// Save configuration to disk
	if err := h.saveConfigToDisk(); err != nil {
		// Handle error - could show error message in UI
		return
	}

	// Update the button grid with new configuration
	buttonGrid := h.components.GetButtonGrid()
	if buttonGrid != nil {
		if currentPage := buttonGrid.GetCurrentPage(); currentPage != nil {
			buttonGrid.SetCurrentPage(currentPage) // Refresh the display
		}
	}
	
	// Return to main view
	h.focusManager.SetFocus(FocusButtonGrid)
}

// updateButtonInConfig updates the button configuration in the current page
func (h *UserActionHandler) updateButtonInConfig(buttonIndex int, buttonConfig *config.ButtonConfig) error {
	buttonGrid := h.components.GetButtonGrid()
	if buttonGrid == nil {
		return fmt.Errorf("button grid not available")
	}

	currentPage := buttonGrid.GetCurrentPage()
	if currentPage == nil {
		return fmt.Errorf("no current page selected")
	}

	// Initialize buttons map if nil
	if currentPage.Buttons == nil {
		currentPage.Buttons = make(map[int]config.ButtonConfig)
	}

	// Update the button configuration
	currentPage.Buttons[buttonIndex] = *buttonConfig

	return nil
}

// saveConfigToDisk saves the current configuration to disk
func (h *UserActionHandler) saveConfigToDisk() error {
	configPath := config.GetConfigPath()
	return config.SaveConfig(h.config, configPath)
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// GetCurrentlyFocusedComponent returns the currently focused component
func (h *UserActionHandler) GetCurrentlyFocusedComponent() interface{} {
	currentFocus := h.focusManager.GetCurrentFocus()
	
	switch currentFocus {
	case FocusPageList:
		return h.components.GetPageList()
	case FocusAppList:
		return h.components.GetAppList()
	case FocusButtonGrid:
		return h.components.GetButtonGrid()
	case FocusButtonDetails:
		return h.components.GetButtonDetails()
	case FocusForm:
		return h.components.GetButtonForm()
	default:
		return nil
	}
}

// IsInFormEditingMode returns true if currently editing a button
func (h *UserActionHandler) IsInFormEditingMode() bool {
	return h.focusManager.GetCurrentFocus() == FocusForm
}