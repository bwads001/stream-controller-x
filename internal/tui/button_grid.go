package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// =============================================================================
// BUTTON GRID COMPONENT
// =============================================================================

// ButtonGrid displays a 3x5 grid of buttons for the current page
type ButtonGrid struct {
	// Grid state
	selectedIndex int
	currentPage   *config.PageLayout
	
	// Display properties
	width  int
	height int
	
	// Styling
	selectedStyle   lipgloss.Style
	unselectedStyle lipgloss.Style
}

// NewButtonGrid creates a new button grid component
func NewButtonGrid() *ButtonGrid {
	return &ButtonGrid{
		selectedIndex: 0,
		width:        60,
		height:       20,
		
		selectedStyle: lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1).
			Align(lipgloss.Center),
			
		unselectedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(1).
			Align(lipgloss.Center),
	}
}

// =============================================================================
// BUBBLETEA INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (b *ButtonGrid) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return b.handleKey(msg)
	}
	
	return nil
}

// View renders the button grid
func (b *ButtonGrid) View() string {
	if b.currentPage == nil {
		return b.renderEmptyGrid()
	}
	
	return b.renderGrid()
}

// =============================================================================
// RENDERING
// =============================================================================

// renderGrid renders the 3x5 button grid
func (b *ButtonGrid) renderGrid() string {
	buttonWidth := (b.width - 8) / 3   // 3 columns with spacing
	buttonHeight := (b.height - 6) / 5 // 5 rows with spacing
	
	if buttonWidth < 8 {
		buttonWidth = 8
	}
	if buttonHeight < 3 {
		buttonHeight = 3
	}
	
	var rows []string
	
	// Create 5 rows of 3 buttons each
	for row := 0; row < 5; row++ {
		var rowButtons []string
		
		for col := 0; col < 3; col++ {
			buttonIndex := row*3 + col
			button := b.renderButton(buttonIndex, buttonWidth, buttonHeight)
			rowButtons = append(rowButtons, button)
		}
		
		rowView := lipgloss.JoinHorizontal(lipgloss.Top, rowButtons...)
		rows = append(rows, rowView)
	}
	
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// renderButton renders a single button
func (b *ButtonGrid) renderButton(index int, width, height int) string {
	isSelected := index == b.selectedIndex
	
	// Get button configuration if it exists
	var buttonConfig *config.ButtonConfig
	if b.currentPage != nil && b.currentPage.Buttons != nil {
		if cfg, exists := b.currentPage.Buttons[index]; exists {
			buttonConfig = &cfg
		}
	}
	
	// Build button content
	var content string
	if buttonConfig != nil {
		// Show configured button
		icon := buttonConfig.Icon
		if icon == "" {
			icon = "⚫" // Default icon
		}
		content = icon + "\n" + buttonConfig.Label
	} else {
		// Show empty button placeholder
		content = "⚪\nEmpty"
	}
	
	// Apply styling
	var style lipgloss.Style
	if isSelected {
		style = b.selectedStyle
	} else {
		style = b.unselectedStyle
	}
	
	return style.Width(width).Height(height).Render(content)
}

// renderEmptyGrid renders placeholder when no page is loaded
func (b *ButtonGrid) renderEmptyGrid() string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(2).
		Align(lipgloss.Center).
		Width(b.width).
		Height(b.height)
		
	return style.Render("No page loaded\n\nSelect a page from the sidebar")
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKey processes keyboard navigation
func (b *ButtonGrid) handleKey(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	switch key {
	case "left", "h":
		if b.selectedIndex%3 > 0 {
			b.selectedIndex--
		}
		
	case "right", "l":
		if b.selectedIndex%3 < 2 && b.selectedIndex < 14 {
			b.selectedIndex++
		}
		
	case "up", "k":
		if b.selectedIndex >= 3 {
			b.selectedIndex -= 3
		}
		
	case "down", "j":
		if b.selectedIndex < 12 {
			b.selectedIndex += 3
		}
	}
	
	return nil
}

// =============================================================================
// PUBLIC METHODS
// =============================================================================

// SetCurrentPage sets the page to display
func (b *ButtonGrid) SetCurrentPage(page *config.PageLayout) {
	b.currentPage = page
	b.selectedIndex = 0 // Reset selection when page changes
}

// GetCurrentPage returns the current page
func (b *ButtonGrid) GetCurrentPage() *config.PageLayout {
	return b.currentPage
}

// GetSelectedIndex returns the currently selected button index
func (b *ButtonGrid) GetSelectedIndex() int {
	return b.selectedIndex
}

// SetSelectedIndex sets the selected button index
func (b *ButtonGrid) SetSelectedIndex(index int) {
	if index >= 0 && index < 15 {
		b.selectedIndex = index
	}
}

// Resize updates the grid dimensions
func (b *ButtonGrid) Resize(width, height int) {
	b.width = width
	b.height = height
}