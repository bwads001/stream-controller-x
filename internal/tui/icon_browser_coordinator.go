package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// =============================================================================
// ICON BROWSER COORDINATOR (PLACEHOLDER)
// =============================================================================

// IconBrowserCoordinator coordinates the icon browser system
// This is a minimal implementation to allow compilation
type IconBrowserCoordinator struct {
	active bool
}

// NewIconBrowserCoordinator creates a new icon browser coordinator
func NewIconBrowserCoordinator() *IconBrowserCoordinator {
	return &IconBrowserCoordinator{
		active: false,
	}
}

// Update handles bubbletea messages
func (c *IconBrowserCoordinator) Update(msg tea.Msg) tea.Cmd {
	return nil
}

// View renders the icon browser
func (c *IconBrowserCoordinator) View(width, height int) string {
	if !c.active {
		return ""
	}
	return "Icon Browser (Coming Soon)"
}

// Show activates the icon browser
func (c *IconBrowserCoordinator) Show() {
	c.active = true
}

// Hide deactivates the icon browser
func (c *IconBrowserCoordinator) Hide() {
	c.active = false
}

// IsActive returns whether the icon browser is active
func (c *IconBrowserCoordinator) IsActive() bool {
	return c.active
}