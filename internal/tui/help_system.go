package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// HELP SYSTEM (PLACEHOLDER)
// =============================================================================

// HelpSystem displays help information
// This is a minimal implementation to allow compilation
type HelpSystem struct {
	width  int
	height int
}

// NewHelpSystem creates a new help system
func NewHelpSystem() *HelpSystem {
	return &HelpSystem{
		width:  80,
		height: 24,
	}
}

// Update handles bubbletea messages
func (h *HelpSystem) Update(msg tea.Msg) tea.Cmd {
	return nil
}

// View renders the help system
func (h *HelpSystem) View(width, height int) string {
	h.width = width
	h.height = height
	
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("170")).
		Padding(2).
		Width(width).
		Height(height).
		Align(lipgloss.Left)
		
	helpText := `Stream Controller Help

Navigation:
• Tab / Shift+Tab - Navigate between sections
• Arrow Keys - Navigate within sections
• Enter - Select/Edit item
• Esc - Go back/Cancel
• ? - Toggle this help
• Ctrl+C or q - Quit application

Button Editing:
• Press Enter on a button to edit it
• Use the form to configure button properties
• Ctrl+S to save changes
• Esc to cancel editing

Coming Soon:
• Icon Browser
• Application Detection
• Advanced Button Types`
	
	return style.Render(helpText)
}

// Resize updates component dimensions
func (h *HelpSystem) Resize(width, height int) {
	h.width = width
	h.height = height
}