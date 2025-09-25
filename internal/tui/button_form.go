package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// BUTTON FORM COMPONENT
// =============================================================================

// ButtonForm implements a complete button editing form with progressive disclosure
type ButtonForm struct {
	// Form state
	state ButtonFormState
	
	// Form fields
	labelField     *TextField
	typeSelector   VisualSelectorField  
	iconSelector   VisualSelectorField
	appSelector    VisualSelectorField
	urlField       *TextField
	commandField   *TextField
	keysField      *TextField
	pathField      *TextField
	formatField    *TextField
	actionSelector VisualSelectorField
	
	// Visible fields (progressive disclosure)
	visibleFields  []VisualSelectorField
	
	// Form callbacks
	onSubmit FormSubmitCallback
	onCancel FormCancelCallback
	
	// Display properties
	width  int
	height int
	active bool
	
	// Styling
	containerStyle lipgloss.Style
	helpStyle      lipgloss.Style
}

// NewButtonForm creates a new button form
func NewButtonForm() *ButtonForm {
	f := &ButtonForm{
		state: ButtonFormState{
			FocusedField:    FieldLabel,
			ExpandedField:   -1,
			ValidationState: make(map[ButtonFieldType]error),
		},
		width:  60,
		height: 30,
		active: false,
		
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1),
			
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true),
	}
	
	// Initialize form fields
	f.initializeFields()
	
	return f
}

// =============================================================================
// FIELD INITIALIZATION
// =============================================================================

// initializeFields creates all form fields
func (f *ButtonForm) initializeFields() {
	// Text fields
	f.labelField = NewTextField("label", "Label", "Button label...")
	f.labelField.SetRequired(true)
	f.labelField.SetWidth(40)
	
	f.urlField = NewTextField("url", "URL", "https://example.com")
	f.urlField.SetWidth(50)
	
	f.commandField = NewTextField("command", "Command", "command to execute")
	f.commandField.SetWidth(40)
	
	f.keysField = NewTextField("keys", "Key Combination", "ctrl+c")
	f.keysField.SetWidth(30)
	
	f.pathField = NewTextField("path", "Path", "/path/to/folder")
	f.pathField.SetWidth(50)
	
	f.formatField = NewTextField("format", "Time Format", "%H:%M:%S")
	f.formatField.SetWidth(30)
	
	// Visual selector fields - all now using real implementations
	f.typeSelector = NewFormTypeSelector()
	f.iconSelector = NewFormIconSelector() 
	f.appSelector = NewFormAppSelector()
	f.actionSelector = NewFormActionSelector()
	
	// Set up initial visible fields for default type
	f.updateVisibleFields()
}

// =============================================================================
// BUBBLETEA INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (f *ButtonForm) Update(msg tea.Msg) tea.Cmd {
	if !f.active {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return f.handleKeyMessage(msg)
	}
	
	return nil
}

// View renders the button form
func (f *ButtonForm) View() string {
	if !f.active {
		return ""
	}
	
	return f.renderForm()
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKeyMessage processes keyboard input
func (f *ButtonForm) handleKeyMessage(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	switch key {
	case "ctrl+s":
		// Form submission
		if f.isValid() {
			f.submit()
		}
		return nil
		
	case "enter":
		return f.handleEnterKey()
		
	default:
		// Route to currently focused field
		return f.routeToFocusedField(msg)
	}
}

// handleEnterKey processes Enter key based on current field state
func (f *ButtonForm) handleEnterKey() tea.Cmd {
	currentField := f.getCurrentField()
	if currentField == nil {
		return nil
	}
	
	// Toggle expansion state for visual selectors
	if currentField.IsExpanded() {
		currentField.HideSelector()
		f.state.ExpandedField = -1
	} else {
		// Close any other expanded field first
		f.closeAllExpandedFields()
		
		// Expand current field
		currentField.ShowSelector()
		f.state.ExpandedField = f.state.FocusedField
	}
	
	// Check if type changed and update visible fields
	if f.state.FocusedField == FieldType {
		f.updateVisibleFields()
	}
	
	return nil
}

// routeToFocusedField routes input to the currently focused field
func (f *ButtonForm) routeToFocusedField(msg tea.Msg) tea.Cmd {
	currentField := f.getCurrentField()
	if currentField != nil {
		return currentField.Update(msg)
	}
	return nil
}

// =============================================================================
// FORM LOGIC
// =============================================================================

// submit collects all field values and submits the form
func (f *ButtonForm) submit() {
	if f.onSubmit == nil {
		return
	}
	
	// Get selected icon name and resolve to Unicode if needed
	selectedIconName := ""
	if iconField := f.iconSelector; iconField != nil {
		if value := iconField.GetSelectedValue(); value != nil {
			if str, ok := value.(string); ok {
				selectedIconName = str
			}
		}
	}
	
	// Create button configuration
	buttonConfig := config.ButtonConfig{
		Type:      f.getFieldValue(FieldType).(string),
		Label:     f.labelField.GetValue(),
		Icon:      selectedIconName,
		BgColor:   config.ColorRGBA{R: 100, G: 100, B: 100, A: 255}, // Default colors
		TextColor: config.ColorRGBA{R: 255, G: 255, B: 255, A: 255},
		URL:       f.urlField.GetValue(),
		Command:   f.commandField.GetValue(), 
		Keys:      f.keysField.GetValue(),
		Path:      f.pathField.GetValue(),
		Format:    f.formatField.GetValue(),
	}
	
	// Handle page action for navigation buttons
	if buttonConfig.Type == "page_nav" {
		if actionValue := f.getFieldValue(FieldAction); actionValue != nil {
			buttonConfig.PageAction = actionValue.(string)
		}
	}
	
	// Parse command arguments if needed
	if buttonConfig.Command != "" && strings.Contains(buttonConfig.Command, " ") {
		parts := strings.Fields(buttonConfig.Command)
		if len(parts) > 1 {
			buttonConfig.Command = parts[0]
			buttonConfig.Args = parts[1:]
		}
	}
	
	f.onSubmit(f.state.ButtonIndex, buttonConfig)
}

// isValid checks if the form is valid for submission
func (f *ButtonForm) isValid() bool {
	f.validateAllFields()
	
	for _, err := range f.state.ValidationState {
		if err != nil {
			return false
		}
	}
	
	return true
}

// validateAllFields validates all visible fields
func (f *ButtonForm) validateAllFields() {
	currentType := f.getFieldValue(FieldType).(string)
	
	// Validate required fields based on button type
	for _, fieldType := range f.getVisibleFieldTypes() {
		f.validateField(fieldType, currentType)
	}
}

// validateField validates a specific field
func (f *ButtonForm) validateField(fieldType ButtonFieldType, buttonType string) {
	f.state.ValidationState[fieldType] = nil // Clear previous error
	
	if !IsFieldRequired(fieldType, buttonType) {
		return
	}
	
	value := f.getFieldValue(fieldType)
	if value == nil || (value == "" && fieldType != FieldIcon) {
		f.state.ValidationState[fieldType] = &ValidationError{ErrFieldRequired}
	}
}

// =============================================================================
// FIELD MANAGEMENT  
// =============================================================================

// updateVisibleFields updates which fields are visible based on button type
func (f *ButtonForm) updateVisibleFields() {
	currentType := f.getFieldValue(FieldType).(string)
	typeDef := GetButtonTypeDefinition(currentType)
	
	// Clear visible fields
	f.visibleFields = nil
	
	// Add fields based on button type definition
	for _, fieldType := range typeDef.Fields {
		switch fieldType {
		case FieldLabel:
			f.visibleFields = append(f.visibleFields, f.labelField)
		case FieldType:
			f.visibleFields = append(f.visibleFields, f.typeSelector)
		case FieldIcon:
			f.visibleFields = append(f.visibleFields, f.iconSelector)
		case FieldApp:
			f.visibleFields = append(f.visibleFields, f.appSelector)
		case FieldURL:
			f.visibleFields = append(f.visibleFields, f.urlField)
		case FieldCommand:
			f.visibleFields = append(f.visibleFields, f.commandField)
		case FieldKeys:
			f.visibleFields = append(f.visibleFields, f.keysField)
		case FieldPath:
			f.visibleFields = append(f.visibleFields, f.pathField)
		case FieldFormat:
			f.visibleFields = append(f.visibleFields, f.formatField)
		case FieldAction:
			f.visibleFields = append(f.visibleFields, f.actionSelector)
		}
	}
	
	// Reset focus to first field if current focus is out of bounds
	if int(f.state.FocusedField) >= len(f.visibleFields) {
		f.state.FocusedField = 0
	}
	
	f.updateFieldFocus()
}

// updateFieldFocus updates focus indicators for all fields
func (f *ButtonForm) updateFieldFocus() {
	for i, field := range f.visibleFields {
		focused := (ButtonFieldType(i) == f.state.FocusedField)
		field.SetFocused(focused)
	}
}

// getCurrentField returns the currently focused field
func (f *ButtonForm) getCurrentField() VisualSelectorField {
	if int(f.state.FocusedField) < len(f.visibleFields) {
		return f.visibleFields[int(f.state.FocusedField)]
	}
	return nil
}

// getFieldValue gets the value of a specific field type
func (f *ButtonForm) getFieldValue(fieldType ButtonFieldType) interface{} {
	switch fieldType {
	case FieldLabel:
		return f.labelField.GetValue()
	case FieldType:
		return f.typeSelector.GetSelectedValue()
	case FieldIcon:
		return f.iconSelector.GetSelectedValue()
	case FieldApp:
		return f.appSelector.GetSelectedValue()
	case FieldURL:
		return f.urlField.GetValue()
	case FieldCommand:
		return f.commandField.GetValue()
	case FieldKeys:
		return f.keysField.GetValue()
	case FieldPath:
		return f.pathField.GetValue()
	case FieldFormat:
		return f.formatField.GetValue()
	case FieldAction:
		return f.actionSelector.GetSelectedValue()
	default:
		return nil
	}
}

// getVisibleFieldTypes returns the field types that are currently visible
func (f *ButtonForm) getVisibleFieldTypes() []ButtonFieldType {
	currentType := f.getFieldValue(FieldType).(string)
	return GetButtonTypeDefinition(currentType).Fields
}

// closeAllExpandedFields closes any expanded selectors
func (f *ButtonForm) closeAllExpandedFields() {
	for _, field := range f.visibleFields {
		field.HideSelector()
	}
	f.state.ExpandedField = -1
}

// =============================================================================
// FORM RENDERING
// =============================================================================

// renderForm renders the complete form
func (f *ButtonForm) renderForm() string {
	// Build field views
	var fieldViews []string
	
	for _, field := range f.visibleFields {
		fieldViews = append(fieldViews, field.View())
	}
	
	// Add help text
	help := f.helpStyle.Render(HelpNavigation)
	
	// Combine all content
	content := lipgloss.JoinVertical(lipgloss.Left,
		"Edit Button Configuration",
		"",
		strings.Join(fieldViews, "\n\n"),
		"",
		help,
	)
	
	// Apply container styling
	return f.containerStyle.Width(f.width).Height(f.height).Render(content)
}

// =============================================================================
// PUBLIC INTERFACE
// =============================================================================

// LoadButtonConfig loads an existing button configuration
func (f *ButtonForm) LoadButtonConfig(buttonConfig config.ButtonConfig, buttonIndex int) {
	f.state.ButtonConfig = buttonConfig
	f.state.ButtonIndex = buttonIndex
	f.state.IsNew = (buttonConfig.Label == "")
	
	// Load values into form fields
	f.labelField.SetValue(buttonConfig.Label)
	f.typeSelector.SetSelectedValue(buttonConfig.Type)
	f.iconSelector.SetSelectedValue(buttonConfig.Icon)
	f.urlField.SetValue(buttonConfig.URL)
	f.commandField.SetValue(buttonConfig.Command)
	f.keysField.SetValue(buttonConfig.Keys)
	f.pathField.SetValue(buttonConfig.Path)
	f.formatField.SetValue(buttonConfig.Format)
	
	if buttonConfig.PageAction != "" {
		f.actionSelector.SetSelectedValue(buttonConfig.PageAction)
	}
	
	// Update visible fields and focus
	f.updateVisibleFields()
	f.state.ExpandedField = -1
}

// SetOnSubmit sets the form submission callback
func (f *ButtonForm) SetOnSubmit(callback FormSubmitCallback) {
	f.onSubmit = callback
}

// SetOnCancel sets the form cancellation callback  
func (f *ButtonForm) SetOnCancel(callback FormCancelCallback) {
	f.onCancel = callback
}

// Show activates the form
func (f *ButtonForm) Show() {
	f.active = true
}

// Hide deactivates the form
func (f *ButtonForm) Hide() {
	f.active = false
	f.closeAllExpandedFields()
}

// IsActive returns whether the form is active
func (f *ButtonForm) IsActive() bool {
	return f.active
}

// Resize updates the form dimensions
func (f *ButtonForm) Resize(width, height int) {
	f.width = width
	f.height = height
}

// =============================================================================
// PLACEHOLDER SELECTOR IMPLEMENTATIONS
// =============================================================================

// ValidationError represents a form validation error
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// All selector implementations now use real components
func NewFormTypeSelector() VisualSelectorField    { return NewTypeSelector() }
func NewFormIconSelector() VisualSelectorField    { return NewIconSelector() }
func NewFormAppSelector() VisualSelectorField     { return NewAppSelector() }
func NewFormActionSelector() VisualSelectorField  { return NewActionSelector() }

// Make TextField implement VisualSelectorField interface
func (t *TextField) GetSelectedValue() interface{} { return t.GetValue() }
func (t *TextField) SetSelectedValue(value interface{}) { 
	if str, ok := value.(string); ok { t.SetValue(str) }
}
func (t *TextField) IsExpanded() bool { return false }
func (t *TextField) ShowSelector() {}
func (t *TextField) HideSelector() {}