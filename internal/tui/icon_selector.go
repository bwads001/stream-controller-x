package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bryan/stream-controller-x/pkg/display"
)

// =============================================================================
// ICON SELECTOR FIELD
// =============================================================================

// IconSelector implements VisualSelectorField for icon selection
type IconSelector struct {
	// Field properties
	name         string
	label        string
	selectedIcon string
	required     bool
	focused      bool
	expanded     bool
	
	// Icon browser
	browser      *IconBrowser
	
	// Styling
	fieldStyle     lipgloss.Style
	focusedStyle   lipgloss.Style
	labelStyle     lipgloss.Style
	valueStyle     lipgloss.Style
	expandedStyle  lipgloss.Style
}

// NewIconSelector creates a new icon selector field
func NewIconSelector() *IconSelector {
	selector := &IconSelector{
		name:         "icon",
		label:        "Icon",
		selectedIcon: "",
		required:     false,
		focused:      false,
		expanded:     false,
		browser:      NewIconBrowser(),
		
		fieldStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1).
			Width(50),
			
		focusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(0, 1).
			Width(50),
			
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true),
			
		valueStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")),
			
		expandedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1),
	}
	
	// Initialize browser
	if err := selector.browser.Initialize(); err != nil {
		// Browser will show error state if initialization fails
	}
	
	// Set up browser callbacks
	selector.browser.SetOnSelection(selector.onIconSelected)
	selector.browser.SetOnCancel(selector.onBrowserCancel)
	
	return selector
}

// =============================================================================
// VISUAL SELECTOR FIELD INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (s *IconSelector) Update(msg tea.Msg) tea.Cmd {
	if s.expanded && s.browser.IsVisible() {
		return s.browser.Update(msg)
	}
	return nil
}

// View renders the icon selector
func (s *IconSelector) View() string {
	if s.expanded && s.browser.IsVisible() {
		return s.renderExpandedView()
	}
	return s.renderCollapsedView()
}

// GetSelectedValue returns the selected icon name
func (s *IconSelector) GetSelectedValue() interface{} {
	return s.selectedIcon
}

// SetSelectedValue sets the selected icon name
func (s *IconSelector) SetSelectedValue(value interface{}) {
	if str, ok := value.(string); ok {
		s.selectedIcon = str
		// Set initial selection in browser
		if s.browser != nil {
			s.browser.SetInitialSelection(str)
		}
	}
}

// IsExpanded returns whether the selector is expanded
func (s *IconSelector) IsExpanded() bool {
	return s.expanded
}

// ShowSelector expands the icon browser
func (s *IconSelector) ShowSelector() {
	s.expanded = true
	if s.browser != nil {
		s.browser.Show()
		// Set initial selection if we have one
		if s.selectedIcon != "" {
			s.browser.SetInitialSelection(s.selectedIcon)
		}
	}
}

// HideSelector collapses the icon browser
func (s *IconSelector) HideSelector() {
	s.expanded = false
	if s.browser != nil {
		s.browser.Hide()
	}
}

// SetFocused sets the focus state
func (s *IconSelector) SetFocused(focused bool) {
	s.focused = focused
}

// IsFocused returns the focus state
func (s *IconSelector) IsFocused() bool {
	return s.focused
}

// GetName returns the field name
func (s *IconSelector) GetName() string {
	return s.name
}

// GetLabel returns the field label
func (s *IconSelector) GetLabel() string {
	return s.label
}

// IsValid returns whether the field is valid
func (s *IconSelector) IsValid() bool {
	if s.required {
		return s.selectedIcon != ""
	}
	return true
}

// SetRequired sets whether the field is required
func (s *IconSelector) SetRequired(required bool) {
	s.required = required
}

// =============================================================================
// RENDERING
// =============================================================================

// renderCollapsedView renders the collapsed field view
func (s *IconSelector) renderCollapsedView() string {
	// Prepare display value
	displayValue := s.getDisplayValue()
	
	// Create field content
	label := s.labelStyle.Render(s.label + ":")
	value := s.valueStyle.Render(displayValue)
	
	content := fmt.Sprintf("%s %s", label, value)
	
	// Add focus indicator and expansion hint
	if s.focused {
		content += " [Press Enter to select]"
		return s.focusedStyle.Render(content)
	}
	
	return s.fieldStyle.Render(content)
}

// renderExpandedView renders the expanded browser view
func (s *IconSelector) renderExpandedView() string {
	// Render the browser with proper sizing
	browserView := s.browser.View()
	
	// Add title overlay
	title := s.labelStyle.Render(fmt.Sprintf("Select %s", s.label))
	
	// Combine title and browser
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		browserView,
	)
	
	return s.expandedStyle.Render(content)
}

// getDisplayValue returns the display value for the field
func (s *IconSelector) getDisplayValue() string {
	if s.selectedIcon == "" {
		if s.required {
			return "(required)"
		}
		return "(none selected)"
	}
	
	// Try to get the Unicode character for display
	unicode, err := display.GetIconUnicodeByName(s.selectedIcon)
	if err != nil {
		// Just show the name if we can't get Unicode
		return s.selectedIcon
	}
	
	return fmt.Sprintf("%s %s", unicode, s.selectedIcon)
}

// =============================================================================
// BROWSER CALLBACKS
// =============================================================================

// onIconSelected handles icon selection from browser
func (s *IconSelector) onIconSelected(glyph display.GlyphInfo) {
	s.selectedIcon = glyph.Name
	s.HideSelector()
}

// onBrowserCancel handles browser cancellation
func (s *IconSelector) onBrowserCancel() {
	s.HideSelector()
}

// =============================================================================
// SIZING AND LAYOUT
// =============================================================================

// Resize updates the selector dimensions
func (s *IconSelector) Resize(width, height int) {
	// Update field styles
	s.fieldStyle = s.fieldStyle.Width(width - 4)
	s.focusedStyle = s.focusedStyle.Width(width - 4)
	s.expandedStyle = s.expandedStyle.Width(width - 2).Height(height - 2)
	
	// Resize browser
	if s.browser != nil {
		s.browser.Resize(width - 6, height - 8) // Account for padding and title
	}
}

// GetPreferredWidth returns the preferred width for the field
func (s *IconSelector) GetPreferredWidth() int {
	return 50
}

// GetPreferredHeight returns the preferred height for the field
func (s *IconSelector) GetPreferredHeight() int {
	if s.expanded {
		return 25 // Enough space for icon browser
	}
	return 3 // Collapsed field height
}

// =============================================================================
// UTILITY METHODS
// =============================================================================

// GetIconUnicode returns the Unicode character for the selected icon
func (s *IconSelector) GetIconUnicode() string {
	if s.selectedIcon == "" {
		return ""
	}
	
	unicode, err := display.GetIconUnicodeByName(s.selectedIcon)
	if err != nil {
		return ""
	}
	
	return unicode
}

// HasSelection returns whether an icon is selected
func (s *IconSelector) HasSelection() bool {
	return s.selectedIcon != ""
}

// ClearSelection clears the selected icon
func (s *IconSelector) ClearSelection() {
	s.selectedIcon = ""
}