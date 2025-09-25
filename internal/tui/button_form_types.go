package tui

import (
	"github.com/bryan/stream-controller-x/pkg/config"
	"github.com/bryan/stream-controller-x/pkg/display"
)

// =============================================================================
// BUTTON FORM STATE TYPES
// =============================================================================

// ButtonFormState manages the complete state of the button editing form
type ButtonFormState struct {
	// Button data
	ButtonConfig   config.ButtonConfig
	ButtonIndex    int
	IsNew          bool
	
	// Form state
	Label          string
	ButtonType     string
	IconName       string
	IconGlyph      *display.GlyphInfo
	AppName        string
	
	// Navigation and focus
	FocusedField    ButtonFieldType
	ExpandedField   ButtonFieldType
	
	// Validation
	ValidationState map[ButtonFieldType]error
}

// ButtonFieldType represents different form field types
type ButtonFieldType int

const (
	FieldLabel ButtonFieldType = iota
	FieldType
	FieldIcon
	FieldApp
	FieldURL
	FieldCommand
	FieldKeys
	FieldPath
	FieldFormat
	FieldAction
)

// =============================================================================
// BUTTON TYPE DEFINITIONS
// =============================================================================

// ButtonTypeDefinition defines which fields are visible for each button type
type ButtonTypeDefinition struct {
	Name        string
	Description string
	Fields      []ButtonFieldType
}

// DefaultButtonType is the default button type for new buttons
const DefaultButtonType = "command"

// GetButtonTypeDefinition returns field requirements for a button type
func GetButtonTypeDefinition(buttonType string) ButtonTypeDefinition {
	switch buttonType {
	case "command":
		return ButtonTypeDefinition{
			Name:        "Command",
			Description: "Launch applications or run commands",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldIcon, FieldApp, FieldCommand},
		}
	case "url":
		return ButtonTypeDefinition{
			Name:        "URL",
			Description: "Open web pages or links",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldIcon, FieldURL},
		}
	case "keyboard":
		return ButtonTypeDefinition{
			Name:        "Keyboard",
			Description: "Send keyboard shortcuts",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldIcon, FieldKeys},
		}
	case "folder":
		return ButtonTypeDefinition{
			Name:        "Folder",
			Description: "Open directories in file manager",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldIcon, FieldPath},
		}
	case "clock":
		return ButtonTypeDefinition{
			Name:        "Clock",
			Description: "Display current time",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldFormat},
		}
	case "page_nav":
		return ButtonTypeDefinition{
			Name:        "Page Navigation",
			Description: "Navigate between pages",
			Fields:      []ButtonFieldType{FieldLabel, FieldType, FieldIcon, FieldAction},
		}
	default:
		return GetButtonTypeDefinition(DefaultButtonType)
	}
}

// GetAllButtonTypes returns all available button types
func GetAllButtonTypes() []ButtonTypeDefinition {
	return []ButtonTypeDefinition{
		GetButtonTypeDefinition("command"),
		GetButtonTypeDefinition("url"),
		GetButtonTypeDefinition("keyboard"),
		GetButtonTypeDefinition("folder"),
		GetButtonTypeDefinition("clock"),
		GetButtonTypeDefinition("page_nav"),
	}
}

// GetButtonTypeFromDefinition returns the type string from a definition
func GetButtonTypeFromDefinition(def ButtonTypeDefinition) string {
	// Map display names back to type strings
	switch def.Name {
	case "Command":
		return "command"
	case "URL":
		return "url"
	case "Keyboard Shortcut":
		return "keyboard"
	case "Folder":
		return "folder"
	case "Clock":
		return "clock"
	case "Page Navigation":
		return "page_nav"
	default:
		return "command"
	}
}

// =============================================================================
// FORM CALLBACKS
// =============================================================================

// FormSubmitCallback is called when the form is submitted
type FormSubmitCallback func(buttonIndex int, buttonConfig config.ButtonConfig)

// FormCancelCallback is called when the form is cancelled
type FormCancelCallback func()

// =============================================================================
// VALIDATION ERRORS
// =============================================================================

// Form validation error types
var (
	ErrFieldRequired = "This field is required"
	ErrInvalidURL    = "Please enter a valid URL"
	ErrInvalidPath   = "Please enter a valid file path"
	ErrInvalidKeys   = "Please enter valid key combinations"
)

// =============================================================================
// FORM NAVIGATION HELPERS
// =============================================================================

// HelpNavigation provides help text for form navigation
const HelpNavigation = "Tab: Next field • Enter: Edit/Select • Ctrl+S: Save • Esc: Cancel"

// GetFieldName returns user-friendly name for a field type
func GetFieldName(fieldType ButtonFieldType) string {
	switch fieldType {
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
		return "Format"
	case FieldAction:
		return "Action"
	default:
		return "Unknown"
	}
}

// IsFieldRequired checks if a field is required for the current button type
func IsFieldRequired(fieldType ButtonFieldType, buttonType string) bool {
	typeDef := GetButtonTypeDefinition(buttonType)
	
	// Label is always required
	if fieldType == FieldLabel {
		return true
	}
	
	// Check if field is in the type definition
	for _, field := range typeDef.Fields {
		if field == fieldType {
			// Required fields vary by type
			switch buttonType {
			case "command":
				return fieldType == FieldLabel || fieldType == FieldCommand
			case "url":
				return fieldType == FieldLabel || fieldType == FieldURL
			case "keyboard":
				return fieldType == FieldLabel || fieldType == FieldKeys
			case "folder":
				return fieldType == FieldLabel || fieldType == FieldPath
			case "page_nav":
				return fieldType == FieldLabel || fieldType == FieldAction
			default:
				return fieldType == FieldLabel
			}
		}
	}
	
	return false
}