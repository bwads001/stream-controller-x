package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// VIEW RENDERER
// =============================================================================

// ViewRenderer handles rendering the complete TUI interface
type ViewRenderer struct {
	width  int
	height int
}

// NewViewRenderer creates a new view renderer
func NewViewRenderer() *ViewRenderer {
	return &ViewRenderer{
		width:  80,
		height: 24,
	}
}

// =============================================================================
// MAIN RENDERING
// =============================================================================

// Render creates the complete TUI view based on current state
func (v *ViewRenderer) Render(components *ComponentRegistry, focusManager *FocusManager, width, height int) string {
	v.width = width
	v.height = height
	
	if !components.IsInitialized() {
		return "Loading components..."
	}
	
	// Handle overlay states first
	if focusManager.IsFormActive() {
		return v.renderButtonEditView(components)
	}
	
	if focusManager.IsIconBrowserActive() {
		return v.renderIconBrowserView(components)
	}
	
	if focusManager.IsHelpActive() {
		return v.renderHelpView(components, width, height)
	}
	
	// Render main interface
	return v.renderMainInterface(components, focusManager)
}

// =============================================================================
// MAIN INTERFACE RENDERING
// =============================================================================

// renderMainInterface renders the main TUI layout (header + sidebar + main content)
func (v *ViewRenderer) renderMainInterface(components *ComponentRegistry, focusManager *FocusManager) string {
	// Render header
	header := v.renderHeader()

	// Calculate layout dimensions (leave room for header)
	sidebarWidth := v.width / 4
	if sidebarWidth < 20 {
		sidebarWidth = 20
	}
	mainWidth := v.width - sidebarWidth - 2

	// Render sidebar
	sidebar := v.renderSidebar(components, focusManager, sidebarWidth)

	// Render main content area
	mainContent := v.renderMainContent(components, focusManager, mainWidth)

	// Combine horizontally
	contentArea := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		mainContent,
	)

	// Combine header and content vertically
	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		contentArea,
	)
}

// renderSidebar renders the left sidebar with page and app lists
func (v *ViewRenderer) renderSidebar(components *ComponentRegistry, focusManager *FocusManager, width int) string {
	// Determine focus styling
	pageListFocused := focusManager.GetCurrentFocus() == FocusPageList
	appListFocused := focusManager.GetCurrentFocus() == FocusAppList
	
	// Style the lists based on focus
	pageListView := v.renderFocusableComponent(
		components.GetPageList().View(),
		pageListFocused,
		width,
	)
	
	appListView := v.renderFocusableComponent(
		components.GetAppList().View(),
		appListFocused,
		width,
	)
	
	// Combine page and app lists vertically
	return lipgloss.JoinVertical(
		lipgloss.Left,
		pageListView,
		appListView,
	)
}

// renderMainContent renders the main content area (button grid or details)
func (v *ViewRenderer) renderMainContent(components *ComponentRegistry, focusManager *FocusManager, width int) string {
	gridFocused := focusManager.GetCurrentFocus() == FocusButtonGrid
	detailsFocused := focusManager.GetCurrentFocus() == FocusButtonDetails
	
	// For now, show button grid. Later we'll implement view switching logic
	if detailsFocused {
		return v.renderFocusableComponent(
			v.renderButtonDetailsView(components),
			true,
			width,
		)
	}
	
	// Default to button grid
	return v.renderFocusableComponent(
		v.renderButtonGridView(components),
		gridFocused,
		width,
	)
}

// =============================================================================
// HEADER RENDERING
// =============================================================================

// renderHeader renders the application header
func (v *ViewRenderer) renderHeader() string {
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("39")). // Bright blue
		Background(lipgloss.Color("0")).   // Black background
		Padding(0, 2).
		Width(v.width).
		Align(lipgloss.Center)

	title := "Stream Controller X - Configuration Interface"
	return headerStyle.Render(title) + "\n"
}

// =============================================================================
// COMPONENT-SPECIFIC RENDERING
// =============================================================================

// renderButtonGridView renders the button grid
func (v *ViewRenderer) renderButtonGridView(components *ComponentRegistry) string {
	return components.GetButtonGrid().View()
}

// renderButtonDetailsView renders the button details panel
func (v *ViewRenderer) renderButtonDetailsView(components *ComponentRegistry) string {
	return components.GetButtonDetails().View(v.width, v.height)
}

// renderButtonEditView renders the button editing form overlay
func (v *ViewRenderer) renderButtonEditView(components *ComponentRegistry) string {
	return components.GetButtonForm().View(v.width, v.height)
}

// renderIconBrowserView renders the icon browser overlay
func (v *ViewRenderer) renderIconBrowserView(components *ComponentRegistry) string {
	// Will be implemented when IconBrowserCoordinator is available
	return "Icon Browser\n[Will be implemented when glyph discovery is ready]"
}

// renderHelpView renders the help overlay
func (v *ViewRenderer) renderHelpView(components *ComponentRegistry, width, height int) string {
	return components.GetHelpSystem().View(width, height)
}

// =============================================================================
// STYLING AND FOCUS INDICATORS
// =============================================================================

// renderFocusableComponent applies focus styling to a component
func (v *ViewRenderer) renderFocusableComponent(content string, focused bool, width int) string {
	if focused {
		// Focused style - bright border
		style := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")). // Bright green
			Padding(1).
			Width(width - 2)
		
		return style.Render(content)
	}
	
	// Unfocused style - dim border
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")). // Dark gray
		Padding(1).
		Width(width - 2)
	
	return style.Render(content)
}

// =============================================================================
// UTILITY METHODS
// =============================================================================

// GetWidth returns the current rendering width
func (v *ViewRenderer) GetWidth() int {
	return v.width
}

// GetHeight returns the current rendering height
func (v *ViewRenderer) GetHeight() int {
	return v.height
}

// SetDimensions updates the renderer dimensions
func (v *ViewRenderer) SetDimensions(width, height int) {
	v.width = width
	v.height = height
}