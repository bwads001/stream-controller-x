package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// =============================================================================
// VISUAL SELECTOR FIELD INTERFACE
// =============================================================================

// VisualSelectorField defines the interface for expandable form field components
// This interface enables consistent behavior across different selector types:
// - Type selector (dropdown with button types)
// - Icon selector (visual grid with icons)
// - App selector (list with applications) 
// - Action selector (dropdown with page actions)
type VisualSelectorField interface {
	// Bubbletea interface
	Update(msg tea.Msg) tea.Cmd
	View() string
	
	// Selection management
	GetSelectedValue() interface{}
	SetSelectedValue(value interface{})
	
	// Expansion state
	IsExpanded() bool
	ShowSelector()
	HideSelector()
	
	// Focus management
	SetFocused(focused bool)
	IsFocused() bool
	
	// Component identification
	GetName() string
	GetLabel() string
	
	// Validation
	IsValid() bool
	SetRequired(required bool)
}