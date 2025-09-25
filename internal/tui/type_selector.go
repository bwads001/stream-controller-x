package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// TYPE SELECTOR FIELD
// =============================================================================

// TypeSelector implements VisualSelectorField for button type selection
type TypeSelector struct {
	// Field properties
	name         string
	label        string
	selectedType string
	required     bool
	focused      bool
	expanded     bool
	
	// Type options
	types         []ButtonTypeDefinition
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

// NewTypeSelector creates a new type selector field
func NewTypeSelector() *TypeSelector {
	selector := &TypeSelector{
		name:         "type",
		label:        "Button Type",
		selectedType: "command", // Default to command type
		required:     true,
		focused:      false,
		expanded:     false,
		types:        GetAllButtonTypes(),
		selectedIndex: 0, // Command is first in list
		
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
			Padding(1).
			Width(60),
			
		itemStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(55),
			
		selectedStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(55).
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
func (s *TypeSelector) Update(msg tea.Msg) tea.Cmd {
	if !s.expanded {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return s.handleKeyMessage(msg)
	}
	
	return nil
}

// View renders the type selector
func (s *TypeSelector) View() string {
	if s.expanded {
		return s.renderExpandedView()
	}
	return s.renderCollapsedView()
}

// GetSelectedValue returns the selected button type
func (s *TypeSelector) GetSelectedValue() interface{} {
	return s.selectedType
}

// SetSelectedValue sets the selected button type
func (s *TypeSelector) SetSelectedValue(value interface{}) {
	if str, ok := value.(string); ok {
		s.selectedType = str
		// Find and select the type in the list
		for i, typeDef := range s.types {
			if GetButtonTypeFromDefinition(typeDef) == str {
				s.selectedIndex = i
				break
			}
		}
	}
}

// IsExpanded returns whether the selector is expanded
func (s *TypeSelector) IsExpanded() bool {
	return s.expanded
}

// ShowSelector expands the type selector
func (s *TypeSelector) ShowSelector() {
	s.expanded = true
}

// HideSelector collapses the type selector
func (s *TypeSelector) HideSelector() {
	s.expanded = false
}

// SetFocused sets the focus state
func (s *TypeSelector) SetFocused(focused bool) {
	s.focused = focused
}

// IsFocused returns the focus state
func (s *TypeSelector) IsFocused() bool {
	return s.focused
}

// GetName returns the field name
func (s *TypeSelector) GetName() string {
	return s.name
}

// GetLabel returns the field label
func (s *TypeSelector) GetLabel() string {
	return s.label
}

// IsValid returns whether the field is valid
func (s *TypeSelector) IsValid() bool {
	if s.required {
		return s.selectedType != ""
	}
	return true
}

// SetRequired sets whether the field is required
func (s *TypeSelector) SetRequired(required bool) {
	s.required = required
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKeyMessage processes keyboard input
func (s *TypeSelector) handleKeyMessage(msg tea.KeyMsg) tea.Cmd {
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
	if key >= "1" && key <= "6" {
		index := int(key[0] - '1')
		if index < len(s.types) {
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
func (s *TypeSelector) moveUp() tea.Cmd {
	if s.selectedIndex > 0 {
		s.selectedIndex--
	}
	return nil
}

// moveDown moves selection down
func (s *TypeSelector) moveDown() tea.Cmd {
	if s.selectedIndex < len(s.types)-1 {
		s.selectedIndex++
	}
	return nil
}

// moveToStart moves to first item
func (s *TypeSelector) moveToStart() tea.Cmd {
	s.selectedIndex = 0
	return nil
}

// moveToEnd moves to last item
func (s *TypeSelector) moveToEnd() tea.Cmd {
	s.selectedIndex = len(s.types) - 1
	return nil
}

// =============================================================================
// ACTIONS
// =============================================================================

// handleSelection handles type selection
func (s *TypeSelector) handleSelection() tea.Cmd {
	if s.selectedIndex < len(s.types) {
		selectedTypeDef := s.types[s.selectedIndex]
		s.selectedType = GetButtonTypeFromDefinition(selectedTypeDef)
		s.HideSelector()
	}
	return nil
}

// =============================================================================
// RENDERING
// =============================================================================

// renderCollapsedView renders the collapsed field view
func (s *TypeSelector) renderCollapsedView() string {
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
func (s *TypeSelector) renderExpandedView() string {
	// Build header
	header := s.labelStyle.Render("Select Button Type")
	
	// Build type list
	var items []string
	for i, typeDef := range s.types {
		selected := i == s.selectedIndex
		
		// Format type entry
		name := fmt.Sprintf("%d. %s", i+1, typeDef.Name)
		desc := fmt.Sprintf("   %s", typeDef.Description)
		
		// Show required fields
		var fieldNames []string
		for _, field := range typeDef.Fields {
			if IsFieldRequired(field, GetButtonTypeFromDefinition(typeDef)) {
				fieldNames = append(fieldNames, GetFieldDisplayName(field))
			}
		}
		
		var reqFields string
		if len(fieldNames) > 0 {
			reqFields = fmt.Sprintf("   Required: %s", joinStrings(fieldNames, ", "))
		}
		
		// Combine content
		content := name + "\n" + desc
		if reqFields != "" {
			content += "\n" + reqFields
		}
		
		// Apply styling
		if selected {
			items = append(items, s.selectedStyle.Render(content))
		} else {
			items = append(items, s.itemStyle.Render(content))
		}
	}
	
	typeList := joinStrings(items, "\n\n")
	
	// Build help
	help := s.helpStyle.Render("↑↓: navigate | Enter/Space: select | 1-6: quick select | Esc: cancel")
	
	// Combine all components
	content := joinStrings([]string{header, "", typeList, "", help}, "\n")
	
	return s.expandedStyle.Render(content)
}

// getDisplayValue returns the display value for the field
func (s *TypeSelector) getDisplayValue() string {
	if s.selectedType == "" {
		return "(select type)"
	}
	
	// Find the type definition to get display name
	for _, typeDef := range s.types {
		if GetButtonTypeFromDefinition(typeDef) == s.selectedType {
			return typeDef.Name
		}
	}
	
	return s.selectedType
}

// =============================================================================
// UTILITY FUNCTIONS
// =============================================================================

// joinStrings joins a slice of strings with a separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	
	return result
}

// GetFieldDisplayName returns a user-friendly field name
func GetFieldDisplayName(field ButtonFieldType) string {
	switch field {
	case FieldLabel:
		return "Label"
	case FieldType:
		return "Type"
	case FieldIcon:
		return "Icon"
	case FieldApp:
		return "Application"
	case FieldURL:
		return "URL"
	case FieldCommand:
		return "Command"
	case FieldKeys:
		return "Key Combination"
	case FieldPath:
		return "Path"
	case FieldFormat:
		return "Time Format"
	case FieldAction:
		return "Action"
	default:
		return "Unknown"
	}
}