package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// ACTION SELECTOR FIELD
// =============================================================================

// ActionOption represents a page navigation action
type ActionOption struct {
	Value       string
	DisplayName string
	Description string
}

// ActionSelector implements VisualSelectorField for page navigation actions
type ActionSelector struct {
	// Field properties
	name           string
	label          string
	selectedAction string
	required       bool
	focused        bool
	expanded       bool
	
	// Action options
	actions       []ActionOption
	selectedIndex int
	
	// Styling
	fieldStyle     lipgloss.Style
	focusedStyle   lipgloss.Style
	labelStyle     lipgloss.Style
	valueStyle     lipgloss.Style
	expandedStyle  lipgloss.Style
	itemStyle      lipgloss.Style
	selectedStyle  lipgloss.Style
	helpStyle      lipgloss.Style
}

// NewActionSelector creates a new action selector field
func NewActionSelector() *ActionSelector {
	actions := []ActionOption{
		{
			Value:       "next",
			DisplayName: "Next Page",
			Description: "Navigate to the next page",
		},
		{
			Value:       "prev", 
			DisplayName: "Previous Page",
			Description: "Navigate to the previous page",
		},
		{
			Value:       "first",
			DisplayName: "First Page",
			Description: "Navigate to the first page",
		},
		{
			Value:       "last",
			DisplayName: "Last Page",
			Description: "Navigate to the last page",
		},
		{
			Value:       "specific",
			DisplayName: "Specific Page",
			Description: "Navigate to a specific page number",
		},
	}
	
	selector := &ActionSelector{
		name:           "action",
		label:          "Page Action",
		selectedAction: "next", // Default to next page
		required:       true,
		focused:        false,
		expanded:       false,
		actions:        actions,
		selectedIndex:  0, // Next is first in list
		
		fieldStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1).
			Width(40),
			
		focusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(0, 1).
			Width(40),
			
		labelStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true),
			
		valueStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("255")),
			
		expandedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1).
			Width(50),
			
		itemStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(45),
			
		selectedStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(45).
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("170")),
			
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true),
	}
	
	return selector
}

// =============================================================================
// VISUAL SELECTOR FIELD INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (s *ActionSelector) Update(msg tea.Msg) tea.Cmd {
	if !s.expanded {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return s.handleKeyMessage(msg)
	}
	
	return nil
}

// View renders the action selector
func (s *ActionSelector) View() string {
	if s.expanded {
		return s.renderExpandedView()
	}
	return s.renderCollapsedView()
}

// GetSelectedValue returns the selected action
func (s *ActionSelector) GetSelectedValue() interface{} {
	return s.selectedAction
}

// SetSelectedValue sets the selected action
func (s *ActionSelector) SetSelectedValue(value interface{}) {
	if str, ok := value.(string); ok {
		s.selectedAction = str
		// Find and select the action in the list
		for i, action := range s.actions {
			if action.Value == str {
				s.selectedIndex = i
				break
			}
		}
	}
}

// IsExpanded returns whether the selector is expanded
func (s *ActionSelector) IsExpanded() bool {
	return s.expanded
}

// ShowSelector expands the action selector
func (s *ActionSelector) ShowSelector() {
	s.expanded = true
}

// HideSelector collapses the action selector
func (s *ActionSelector) HideSelector() {
	s.expanded = false
}

// SetFocused sets the focus state
func (s *ActionSelector) SetFocused(focused bool) {
	s.focused = focused
}

// IsFocused returns the focus state
func (s *ActionSelector) IsFocused() bool {
	return s.focused
}

// GetName returns the field name
func (s *ActionSelector) GetName() string {
	return s.name
}

// GetLabel returns the field label
func (s *ActionSelector) GetLabel() string {
	return s.label
}

// IsValid returns whether the field is valid
func (s *ActionSelector) IsValid() bool {
	if s.required {
		return s.selectedAction != ""
	}
	return true
}

// SetRequired sets whether the field is required
func (s *ActionSelector) SetRequired(required bool) {
	s.required = required
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKeyMessage processes keyboard input
func (s *ActionSelector) handleKeyMessage(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	switch key {
	case "esc":
		s.HideSelector()
		return nil
		
	case "enter", " ":
		return s.handleSelection()
		
	case "up", "k":
		return s.moveUp()
		
	case "down", "j":
		return s.moveDown()
		
	case "home":
		return s.moveToStart()
		
	case "end":
		return s.moveToEnd()
	}
	
	// Handle number keys for quick selection
	if key >= "1" && key <= "5" {
		index := int(key[0] - '1')
		if index < len(s.actions) {
			s.selectedIndex = index
			return s.handleSelection()
		}
	}
	
	return nil
}

// =============================================================================
// NAVIGATION
// =============================================================================

// moveUp moves selection up
func (s *ActionSelector) moveUp() tea.Cmd {
	if s.selectedIndex > 0 {
		s.selectedIndex--
	}
	return nil
}

// moveDown moves selection down
func (s *ActionSelector) moveDown() tea.Cmd {
	if s.selectedIndex < len(s.actions)-1 {
		s.selectedIndex++
	}
	return nil
}

// moveToStart moves to first item
func (s *ActionSelector) moveToStart() tea.Cmd {
	s.selectedIndex = 0
	return nil
}

// moveToEnd moves to last item
func (s *ActionSelector) moveToEnd() tea.Cmd {
	s.selectedIndex = len(s.actions) - 1
	return nil
}

// =============================================================================
// ACTIONS
// =============================================================================

// handleSelection handles action selection
func (s *ActionSelector) handleSelection() tea.Cmd {
	if s.selectedIndex < len(s.actions) {
		selectedAction := s.actions[s.selectedIndex]
		s.selectedAction = selectedAction.Value
		s.HideSelector()
	}
	return nil
}

// =============================================================================
// RENDERING
// =============================================================================

// renderCollapsedView renders the collapsed field view
func (s *ActionSelector) renderCollapsedView() string {
	// Get display value
	displayValue := s.getDisplayValue()
	
	// Create field content
	label := s.labelStyle.Render(s.label + ":")
	value := s.valueStyle.Render(displayValue)
	
	content := fmt.Sprintf("%s %s", label, value)
	
	// Add focus indicator
	if s.focused {
		content += " [Press Enter to select]"
		return s.focusedStyle.Render(content)
	}
	
	return s.fieldStyle.Render(content)
}

// renderExpandedView renders the expanded selector view
func (s *ActionSelector) renderExpandedView() string {
	// Build header
	header := s.labelStyle.Render("Select Page Action")
	
	// Build action list
	var items []string
	for i, action := range s.actions {
		selected := i == s.selectedIndex
		
		// Format action entry
		name := fmt.Sprintf("%d. %s", i+1, action.DisplayName)
		desc := fmt.Sprintf("   %s", action.Description)
		
		// Combine content
		content := name + "\n" + desc
		
		// Apply styling
		if selected {
			items = append(items, s.selectedStyle.Render(content))
		} else {
			items = append(items, s.itemStyle.Render(content))
		}
	}
	
	actionList := joinActionStrings(items, "\n\n")
	
	// Build help
	help := s.helpStyle.Render("↑↓: navigate | Enter/Space: select | 1-5: quick select | Esc: cancel")
	
	// Combine all components
	content := joinActionStrings([]string{header, "", actionList, "", help}, "\n")
	
	return s.expandedStyle.Render(content)
}

// getDisplayValue returns the display value for the field
func (s *ActionSelector) getDisplayValue() string {
	if s.selectedAction == "" {
		return "(select action)"
	}
	
	// Find the action to get display name
	for _, action := range s.actions {
		if action.Value == s.selectedAction {
			return action.DisplayName
		}
	}
	
	return s.selectedAction
}

// =============================================================================
// UTILITY FUNCTIONS
// =============================================================================

// joinActionStrings joins a slice of strings with a separator
func joinActionStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	
	return result
}