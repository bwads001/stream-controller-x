package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// TEXTFIELD COMPONENT
// =============================================================================

// TextField is a bubbletea text input component with validation
type TextField struct {
	// Component identification
	name        string
	label       string
	placeholder string
	
	// Input state
	value       string
	cursor      int
	focused     bool
	
	// Validation
	required    bool
	validator   func(string) error
	errorText   string
	
	// Display properties
	width       int
	maxLength   int
	
	// Styling
	focusedStyle   lipgloss.Style
	unfocusedStyle lipgloss.Style
	errorStyle     lipgloss.Style
}

// NewTextField creates a new text field component
func NewTextField(name, label, placeholder string) *TextField {
	return &TextField{
		name:        name,
		label:       label,
		placeholder: placeholder,
		value:       "",
		cursor:      0,
		focused:     false,
		required:    false,
		width:       40,
		maxLength:   100,
		
		// Default styling
		focusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(0, 1),
		unfocusedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1),
		errorStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("160")).
			Padding(0, 1),
	}
}

// =============================================================================
// BUBBLETEA INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (t *TextField) Update(msg tea.Msg) tea.Cmd {
	if !t.focused {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return t.handleKey(msg)
	}
	
	return nil
}

// View renders the text field
func (t *TextField) View() string {
	// Build the input content
	displayValue := t.value
	if displayValue == "" && !t.focused {
		displayValue = t.placeholder
	}
	
	// Add cursor if focused
	if t.focused {
		if t.cursor >= len(displayValue) {
			displayValue += "█"
		} else {
			displayValue = displayValue[:t.cursor] + "█" + displayValue[t.cursor:]
		}
	}
	
	// Truncate if too long
	if len(displayValue) > t.width-4 { // Account for padding and borders
		displayValue = displayValue[:t.width-4]
	}
	
	// Choose style based on state
	var style lipgloss.Style
	if t.errorText != "" {
		style = t.errorStyle
	} else if t.focused {
		style = t.focusedStyle
	} else {
		style = t.unfocusedStyle
	}
	
	// Apply width
	style = style.Width(t.width)
	
	// Build the complete field view
	fieldView := style.Render(displayValue)
	
	// Add label and error if present
	parts := []string{t.label + ":"}
	parts = append(parts, fieldView)
	
	if t.errorText != "" {
		errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("160"))
		parts = append(parts, errorStyle.Render("  "+t.errorText))
	}
	
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKey processes keyboard input
func (t *TextField) handleKey(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	switch key {
	case "left", "ctrl+b":
		if t.cursor > 0 {
			t.cursor--
		}
		
	case "right", "ctrl+f":
		if t.cursor < len(t.value) {
			t.cursor++
		}
		
	case "home", "ctrl+a":
		t.cursor = 0
		
	case "end", "ctrl+e":
		t.cursor = len(t.value)
		
	case "backspace", "ctrl+h":
		if t.cursor > 0 {
			t.value = t.value[:t.cursor-1] + t.value[t.cursor:]
			t.cursor--
			t.validate()
		}
		
	case "delete", "ctrl+d":
		if t.cursor < len(t.value) {
			t.value = t.value[:t.cursor] + t.value[t.cursor+1:]
			t.validate()
		}
		
	case "ctrl+w":
		// Delete word backwards
		if t.cursor > 0 {
			start := t.cursor
			for start > 0 && t.value[start-1] == ' ' {
				start--
			}
			for start > 0 && t.value[start-1] != ' ' {
				start--
			}
			t.value = t.value[:start] + t.value[t.cursor:]
			t.cursor = start
			t.validate()
		}
		
	case "ctrl+u":
		// Delete to beginning of line
		t.value = t.value[t.cursor:]
		t.cursor = 0
		t.validate()
		
	case "ctrl+k":
		// Delete to end of line
		t.value = t.value[:t.cursor]
		t.validate()
		
	default:
		// Handle regular character input
		if len(key) == 1 && len(t.value) < t.maxLength {
			rune := []rune(key)[0]
			if rune >= 32 && rune != 127 { // Printable characters only
				t.value = t.value[:t.cursor] + key + t.value[t.cursor:]
				t.cursor++
				t.validate()
			}
		}
	}
	
	return nil
}

// =============================================================================
// PUBLIC METHODS
// =============================================================================

// SetValue sets the field value
func (t *TextField) SetValue(value string) {
	t.value = value
	t.cursor = len(value)
	t.validate()
}

// GetValue returns the current field value
func (t *TextField) GetValue() string {
	return t.value
}

// SetFocused sets the focus state
func (t *TextField) SetFocused(focused bool) {
	t.focused = focused
	if focused {
		t.cursor = len(t.value)
	}
}

// IsFocused returns whether the field is focused
func (t *TextField) IsFocused() bool {
	return t.focused
}

// SetRequired sets whether the field is required
func (t *TextField) SetRequired(required bool) {
	t.required = required
	t.validate()
}

// IsValid returns whether the field is valid
func (t *TextField) IsValid() bool {
	return t.errorText == ""
}

// SetValidator sets a custom validation function
func (t *TextField) SetValidator(validator func(string) error) {
	t.validator = validator
	t.validate()
}

// SetWidth sets the field width
func (t *TextField) SetWidth(width int) {
	t.width = width
}

// SetMaxLength sets the maximum input length
func (t *TextField) SetMaxLength(length int) {
	t.maxLength = length
}

// GetName returns the field name
func (t *TextField) GetName() string {
	return t.name
}

// GetLabel returns the field label
func (t *TextField) GetLabel() string {
	return t.label
}

// =============================================================================
// VALIDATION
// =============================================================================

// validate checks the current value against validation rules
func (t *TextField) validate() {
	t.errorText = ""
	
	// Check if required field is empty
	if t.required && strings.TrimSpace(t.value) == "" {
		t.errorText = ErrFieldRequired
		return
	}
	
	// Run custom validator if present
	if t.validator != nil && t.value != "" {
		if err := t.validator(t.value); err != nil {
			t.errorText = err.Error()
		}
	}
}