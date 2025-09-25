package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// BUTTON DETAILS COMPONENT (PLACEHOLDER)
// =============================================================================

// ButtonDetails displays detailed information about the selected button
// This is a minimal implementation to allow compilation
type ButtonDetails struct {
	width  int
	height int
}

// NewButtonDetails creates a new button details component
func NewButtonDetails() *ButtonDetails {
	return &ButtonDetails{
		width:  40,
		height: 20,
	}
}

// Update handles bubbletea messages
func (d *ButtonDetails) Update(msg tea.Msg) tea.Cmd {
	return nil
}

// View renders the button details
func (d *ButtonDetails) View(width, height int) string {
	d.width = width
	d.height = height
	
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1).
		Width(width).
		Height(height).
		Align(lipgloss.Center)
		
	return style.Render("Button Details\n(Coming Soon)")
}

// Resize updates component dimensions
func (d *ButtonDetails) Resize(width, height int) {
	d.width = width
	d.height = height
}