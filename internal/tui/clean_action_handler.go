package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	pkgconfig "github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// CLEAN ACTION HANDLER - DOMAIN-DRIVEN REPLACEMENT
// =============================================================================

// CleanActionHandler processes user interactions using clean architecture
type CleanActionHandler struct {
	services     *TUIServices
	components   *ComponentRegistry
	focusManager *FocusManager
	currentPage  *pkgconfig.PageLayout
}

// NewCleanActionHandler creates a new domain-driven action handler
func NewCleanActionHandler(services *TUIServices, components *ComponentRegistry, focusManager *FocusManager) *CleanActionHandler {
	return &CleanActionHandler{
		services:     services,
		components:   components,
		focusManager: focusManager,
	}
}

// SetCurrentPage updates the current page context
func (h *CleanActionHandler) SetCurrentPage(page *pkgconfig.PageLayout) {
	h.currentPage = page
}

// =============================================================================
// ACTION HANDLING
// =============================================================================

// HandleAction processes user actions using clean architecture principles
func (h *CleanActionHandler) HandleAction(msg tea.KeyMsg) tea.Cmd {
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

func (h *CleanActionHandler) handleTabNavigation() tea.Cmd {
	h.focusManager.NavigateNext()
	return nil
}

func (h *CleanActionHandler) handleShiftTabNavigation() tea.Cmd {
	h.focusManager.NavigatePrevious()
	return nil
}

// =============================================================================
// INTERACTION ACTIONS
// =============================================================================

func (h *CleanActionHandler) handleEnterAction(currentFocus FocusArea) tea.Cmd {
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
		return nil
	}
}

func (h *CleanActionHandler) handleEscapeAction(currentFocus FocusArea) tea.Cmd {
	switch currentFocus {
	case FocusForm:
		// Exit button editing and return to button grid
		h.focusManager.FocusButtonGrid()
		return nil

	case FocusButtonGrid, FocusButtonDetails:
		// Return focus to sidebar
		h.focusManager.SetFocus(FocusPageList)
		return nil

	default:
		return nil
	}
}

// =============================================================================
// SPECIFIC ACTIONS - CLEAN ARCHITECTURE VERSION
// =============================================================================

// handlePageSelection processes page selection using domain services
func (h *CleanActionHandler) handlePageSelection() tea.Cmd {
	pageList := h.components.GetPageList()
	selectedIndex := pageList.Index()

	config := h.services.GetConfig()
	if selectedIndex < len(config.Pages) {
		selectedPage := &config.Pages[selectedIndex]

		// Update current page context
		h.currentPage = selectedPage

		// Update button grid
		h.components.GetButtonGrid().SetCurrentPage(selectedPage)

		// Switch focus to button grid
		h.focusManager.FocusButtonGrid()
	}

	return nil
}

// handleAppSelection processes app selection using domain services
func (h *CleanActionHandler) handleAppSelection() tea.Cmd {
	appList := h.components.GetAppList()
	selectedIndex := appList.Index()

	config := h.services.GetConfig()
	if selectedIndex < len(config.Apps) {
		selectedApp := &config.Apps[selectedIndex]

		// Create virtual page from app configuration
		appPage := &pkgconfig.PageLayout{
			Name:        selectedApp.Name,
			Description: "App-specific buttons: " + selectedApp.Name,
			Buttons:     selectedApp.Buttons,
		}

		// Update current page context
		h.currentPage = appPage

		// Update button grid
		h.components.GetButtonGrid().SetCurrentPage(appPage)

		// Switch focus to button grid
		h.focusManager.FocusButtonGrid()
	}

	return nil
}

// handleButtonEdit opens button editing using clean architecture
func (h *CleanActionHandler) handleButtonEdit() tea.Cmd {
	buttonGrid := h.components.GetButtonGrid()
	if buttonGrid == nil || h.currentPage == nil {
		return nil
	}

	selectedIndex := buttonGrid.GetSelectedIndex()

	// Get existing button configuration using domain service
	var existingConfig *pkgconfig.ButtonConfig
	configApp := h.services.GetConfigApp()

	if buttonConfig, err := configApp.GetButton(h.currentPage.Name, selectedIndex); err == nil {
		existingConfig = buttonConfig
	}

	// Start button editing with clean submission handler
	buttonForm := h.components.GetButtonForm()
	if buttonForm != nil {
		buttonForm.StartEdit(selectedIndex, existingConfig, h.onButtonSubmitClean)
	}

	// Switch to form focus
	h.focusManager.SetFocus(FocusForm)

	return nil
}

// =============================================================================
// FORM CALLBACKS - CLEAN ARCHITECTURE VERSION
// =============================================================================

// onButtonSubmitClean handles button form submission using domain services
func (h *CleanActionHandler) onButtonSubmitClean(buttonIndex int, values map[string]string) {
	if h.currentPage == nil {
		return
	}

	// Convert form values to ButtonConfig
	buttonConfig := h.convertFormToButtonConfig(values)

	// Use domain service to update button - this handles validation, events, etc.
	var err error
	if h.isAppPage() {
		err = h.services.UpdateAppButton(h.currentPage.Name, buttonIndex, buttonConfig)
	} else {
		err = h.services.UpdateButton(h.currentPage.Name, buttonIndex, buttonConfig)
	}

	if err != nil {
		// TODO: Show error message in UI - for now just return
		return
	}

	// Save configuration using domain service
	if err := h.services.SaveConfiguration(); err != nil {
		// TODO: Show error message in UI
		return
	}

	// Refresh UI state from domain services
	if err := h.services.RefreshConfig(); err != nil {
		// TODO: Show error message in UI
		return
	}

	// Update current page from refreshed config
	h.refreshCurrentPageFromConfig()

	// Update button grid with refreshed page
	buttonGrid := h.components.GetButtonGrid()
	if buttonGrid != nil {
		buttonGrid.SetCurrentPage(h.currentPage)
	}

	// Return to button grid focus
	h.focusManager.SetFocus(FocusButtonGrid)
}

// =============================================================================
// HELPER METHODS
// =============================================================================

// convertFormToButtonConfig converts form values to ButtonConfig
func (h *CleanActionHandler) convertFormToButtonConfig(values map[string]string) pkgconfig.ButtonConfig {
	buttonConfig := pkgconfig.ButtonConfig{
		Type:    values["type"],
		Label:   values["label"],
		Icon:    values["icon"],
		URL:     values["url"],
		Command: values["command"],
		Keys:    values["keys"],
		Path:    values["path"],
		Format:  values["format"],
	}

	// Parse args if provided
	if argsStr := values["args"]; argsStr != "" {
		buttonConfig.Args = strings.Fields(argsStr)
	}

	// Set default colors if not specified
	if buttonConfig.BgColor.R == 0 && buttonConfig.BgColor.G == 0 && buttonConfig.BgColor.B == 0 {
		buttonConfig.BgColor = pkgconfig.ColorRGBA{R: 50, G: 50, B: 50, A: 255}
	}
	if buttonConfig.TextColor.R == 0 && buttonConfig.TextColor.G == 0 && buttonConfig.TextColor.B == 0 {
		buttonConfig.TextColor = pkgconfig.ColorRGBA{R: 255, G: 255, B: 255, A: 255}
	}

	return buttonConfig
}

// isAppPage checks if current page is an app-specific page
func (h *CleanActionHandler) isAppPage() bool {
	if h.currentPage == nil {
		return false
	}

	// Check if page name matches any app name
	config := h.services.GetConfig()
	for _, app := range config.Apps {
		if app.Name == h.currentPage.Name {
			return true
		}
	}

	return false
}

// refreshCurrentPageFromConfig updates current page from the refreshed config
func (h *CleanActionHandler) refreshCurrentPageFromConfig() {
	if h.currentPage == nil {
		return
	}

	config := h.services.GetConfig()

	// Check if it's an app page
	if h.isAppPage() {
		for _, app := range config.Apps {
			if app.Name == h.currentPage.Name {
				h.currentPage = &pkgconfig.PageLayout{
					Name:        app.Name,
					Description: "App-specific buttons: " + app.Name,
					Buttons:     app.Buttons,
				}
				return
			}
		}
	} else {
		// Regular page
		for _, page := range config.Pages {
			if page.Name == h.currentPage.Name {
				h.currentPage = &page
				return
			}
		}
	}
}

// GetCurrentlyFocusedComponent returns the currently focused component
func (h *CleanActionHandler) GetCurrentlyFocusedComponent() interface{} {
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
func (h *CleanActionHandler) IsInFormEditingMode() bool {
	return h.focusManager.GetCurrentFocus() == FocusForm
}

// GetCurrentPage returns the current page
func (h *CleanActionHandler) GetCurrentPage() *pkgconfig.PageLayout {
	return h.currentPage
}