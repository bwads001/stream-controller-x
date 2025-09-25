package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/bryan/stream-controller-x/pkg/display"
)

// =============================================================================
// ICON BROWSER COMPONENT
// =============================================================================

// IconBrowser provides a visual interface for selecting icons from 11,604+ glyphs
type IconBrowser struct {
	// Glyph data
	allGlyphs     []display.GlyphInfo
	filteredGlyphs []display.GlyphInfo
	
	// Selection state
	selectedIndex int
	currentPage   int
	itemsPerPage  int
	
	// Search and filtering
	searchQuery   string
	searchMode    bool
	
	// Display properties
	width         int
	height        int
	columns       int
	rows          int
	visible       bool
	
	// Selection callback
	onSelection   func(glyph display.GlyphInfo)
	onCancel      func()
	
	// Styling
	containerStyle lipgloss.Style
	headerStyle    lipgloss.Style
	glyphStyle     lipgloss.Style
	selectedStyle  lipgloss.Style
	searchStyle    lipgloss.Style
	helpStyle      lipgloss.Style
}

// NewIconBrowser creates a new icon browser
func NewIconBrowser() *IconBrowser {
	return &IconBrowser{
		selectedIndex: 0,
		currentPage:   0,
		itemsPerPage:  35,  // 7 columns x 5 rows
		columns:       7,
		rows:          5,
		searchQuery:   "",
		searchMode:    false,
		visible:       false,
		
		containerStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("170")).
			Padding(1),
			
		headerStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true),
			
		glyphStyle: lipgloss.NewStyle().
			Width(8).
			Height(3).
			Align(lipgloss.Center, lipgloss.Center).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240")),
			
		selectedStyle: lipgloss.NewStyle().
			Width(8).
			Height(3).
			Align(lipgloss.Center, lipgloss.Center).
			Border(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("170")).
			Background(lipgloss.Color("236")),
			
		searchStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")).
			Bold(true),
			
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true),
	}
}

// =============================================================================
// INITIALIZATION
// =============================================================================

// Initialize loads all available glyphs and sets up the browser
func (b *IconBrowser) Initialize() error {
	glyphs, err := display.GetAllGlyphsWithInfo()
	if err != nil {
		return fmt.Errorf("failed to load glyphs: %v", err)
	}
	
	b.allGlyphs = glyphs
	b.filteredGlyphs = glyphs
	b.updatePagination()
	
	return nil
}

// =============================================================================
// BUBBLETEA INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (b *IconBrowser) Update(msg tea.Msg) tea.Cmd {
	if !b.visible {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return b.handleKeyMessage(msg)
	}
	
	return nil
}

// View renders the icon browser
func (b *IconBrowser) View() string {
	if !b.visible {
		return ""
	}
	
	return b.renderBrowser()
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKeyMessage processes keyboard input
func (b *IconBrowser) handleKeyMessage(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	// Handle search mode
	if b.searchMode {
		return b.handleSearchInput(key)
	}
	
	// Handle navigation and actions
	switch key {
	case "esc":
		return b.handleCancel()
		
	case "enter", " ":
		return b.handleSelection()
		
	case "/":
		return b.startSearch()
		
	case "c":
		return b.clearSearch()
		
	case "left", "h":
		return b.moveLeft()
		
	case "right", "l":
		return b.moveRight()
		
	case "up", "k":
		return b.moveUp()
		
	case "down", "j":
		return b.moveDown()
		
	case "home":
		return b.moveToStart()
		
	case "end":
		return b.moveToEnd()
		
	case "pgup":
		return b.previousPage()
		
	case "pgdn":
		return b.nextPage()
	}
	
	return nil
}

// handleSearchInput processes search input
func (b *IconBrowser) handleSearchInput(key string) tea.Cmd {
	switch key {
	case "enter":
		return b.endSearch()
		
	case "esc":
		return b.cancelSearch()
		
	case "backspace":
		if len(b.searchQuery) > 0 {
			b.searchQuery = b.searchQuery[:len(b.searchQuery)-1]
			b.applyFilter()
		}
		return nil
		
	default:
		// Add character to search query
		if len(key) == 1 && key >= " " && key <= "~" {
			b.searchQuery += key
			b.applyFilter()
		}
		return nil
	}
}

// =============================================================================
// NAVIGATION ACTIONS
// =============================================================================

// moveLeft moves selection left
func (b *IconBrowser) moveLeft() tea.Cmd {
	if b.selectedIndex > 0 {
		b.selectedIndex--
		b.updateCurrentPage()
	}
	return nil
}

// moveRight moves selection right
func (b *IconBrowser) moveRight() tea.Cmd {
	if b.selectedIndex < len(b.filteredGlyphs)-1 {
		b.selectedIndex++
		b.updateCurrentPage()
	}
	return nil
}

// moveUp moves selection up
func (b *IconBrowser) moveUp() tea.Cmd {
	newIndex := b.selectedIndex - b.columns
	if newIndex >= 0 {
		b.selectedIndex = newIndex
		b.updateCurrentPage()
	}
	return nil
}

// moveDown moves selection down
func (b *IconBrowser) moveDown() tea.Cmd {
	newIndex := b.selectedIndex + b.columns
	if newIndex < len(b.filteredGlyphs) {
		b.selectedIndex = newIndex
		b.updateCurrentPage()
	}
	return nil
}

// moveToStart moves to first item
func (b *IconBrowser) moveToStart() tea.Cmd {
	b.selectedIndex = 0
	b.currentPage = 0
	return nil
}

// moveToEnd moves to last item
func (b *IconBrowser) moveToEnd() tea.Cmd {
	if len(b.filteredGlyphs) > 0 {
		b.selectedIndex = len(b.filteredGlyphs) - 1
		b.updateCurrentPage()
	}
	return nil
}

// nextPage moves to next page
func (b *IconBrowser) nextPage() tea.Cmd {
	maxPage := (len(b.filteredGlyphs) - 1) / b.itemsPerPage
	if b.currentPage < maxPage {
		b.currentPage++
		b.selectedIndex = b.currentPage * b.itemsPerPage
	}
	return nil
}

// previousPage moves to previous page
func (b *IconBrowser) previousPage() tea.Cmd {
	if b.currentPage > 0 {
		b.currentPage--
		b.selectedIndex = b.currentPage * b.itemsPerPage
	}
	return nil
}

// =============================================================================
// SEARCH FUNCTIONALITY
// =============================================================================

// startSearch enters search mode
func (b *IconBrowser) startSearch() tea.Cmd {
	b.searchMode = true
	return nil
}

// endSearch exits search mode and applies filter
func (b *IconBrowser) endSearch() tea.Cmd {
	b.searchMode = false
	return nil
}

// cancelSearch exits search mode and clears search
func (b *IconBrowser) cancelSearch() tea.Cmd {
	b.searchMode = false
	b.searchQuery = ""
	b.applyFilter()
	return nil
}

// clearSearch clears the search query
func (b *IconBrowser) clearSearch() tea.Cmd {
	b.searchQuery = ""
	b.applyFilter()
	return nil
}

// applyFilter filters glyphs based on search query
func (b *IconBrowser) applyFilter() {
	if b.searchQuery == "" {
		b.filteredGlyphs = b.allGlyphs
	} else {
		query := strings.ToLower(b.searchQuery)
		var filtered []display.GlyphInfo
		
		for _, glyph := range b.allGlyphs {
			if strings.Contains(strings.ToLower(glyph.Name), query) {
				filtered = append(filtered, glyph)
			}
		}
		
		b.filteredGlyphs = filtered
	}
	
	// Reset selection to first item after filtering
	b.selectedIndex = 0
	b.currentPage = 0
	b.updatePagination()
}

// =============================================================================
// SELECTION ACTIONS
// =============================================================================

// handleSelection handles icon selection
func (b *IconBrowser) handleSelection() tea.Cmd {
	if len(b.filteredGlyphs) > 0 && b.selectedIndex < len(b.filteredGlyphs) {
		selectedGlyph := b.filteredGlyphs[b.selectedIndex]
		if b.onSelection != nil {
			b.onSelection(selectedGlyph)
		}
	}
	return nil
}

// handleCancel handles cancellation
func (b *IconBrowser) handleCancel() tea.Cmd {
	if b.onCancel != nil {
		b.onCancel()
	}
	return nil
}

// =============================================================================
// PAGINATION
// =============================================================================

// updateCurrentPage updates current page based on selected index
func (b *IconBrowser) updateCurrentPage() {
	b.currentPage = b.selectedIndex / b.itemsPerPage
}

// updatePagination recalculates pagination after filtering
func (b *IconBrowser) updatePagination() {
	if len(b.filteredGlyphs) == 0 {
		b.itemsPerPage = 1
		return
	}
	
	// Calculate items per page based on grid size
	b.itemsPerPage = b.columns * b.rows
	
	// Ensure selected index is valid
	if b.selectedIndex >= len(b.filteredGlyphs) {
		b.selectedIndex = len(b.filteredGlyphs) - 1
	}
	if b.selectedIndex < 0 {
		b.selectedIndex = 0
	}
	
	b.updateCurrentPage()
}

// =============================================================================
// RENDERING
// =============================================================================

// renderBrowser renders the complete icon browser interface
func (b *IconBrowser) renderBrowser() string {
	if len(b.filteredGlyphs) == 0 {
		return b.renderEmptyState()
	}
	
	// Build components
	header := b.renderHeader()
	search := b.renderSearchBar()
	grid := b.renderIconGrid()
	footer := b.renderFooter()
	help := b.renderHelp()
	
	// Combine components
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		search,
		"",
		grid,
		"",
		footer,
		help,
	)
	
	return b.containerStyle.Width(b.width).Height(b.height).Render(content)
}

// renderHeader renders the browser header
func (b *IconBrowser) renderHeader() string {
	title := "Icon Browser"
	stats := fmt.Sprintf("(%d icons available)", len(b.filteredGlyphs))
	return b.headerStyle.Render(title + " " + stats)
}

// renderSearchBar renders the search input
func (b *IconBrowser) renderSearchBar() string {
	prompt := "Search: "
	query := b.searchQuery
	cursor := ""
	
	if b.searchMode {
		cursor = "█" // Show cursor in search mode
		prompt = "Search (active): "
	}
	
	searchText := prompt + query + cursor
	return b.searchStyle.Render(searchText)
}

// renderIconGrid renders the main icon grid
func (b *IconBrowser) renderIconGrid() string {
	start := b.currentPage * b.itemsPerPage
	end := start + b.itemsPerPage
	if end > len(b.filteredGlyphs) {
		end = len(b.filteredGlyphs)
	}
	
	var rows []string
	
	for row := 0; row < b.rows; row++ {
		var cells []string
		
		for col := 0; col < b.columns; col++ {
			index := start + row*b.columns + col
			if index >= end {
				// Empty cell
				cells = append(cells, b.glyphStyle.Render(""))
				continue
			}
			
			glyph := b.filteredGlyphs[index]
			selected := index == b.selectedIndex
			
			// Create cell content
			content := fmt.Sprintf("%s\n%s", glyph.Unicode, b.truncateName(glyph.Name, 6))
			
			// Apply styling
			if selected {
				cells = append(cells, b.selectedStyle.Render(content))
			} else {
				cells = append(cells, b.glyphStyle.Render(content))
			}
		}
		
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}
	
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

// renderFooter renders pagination info
func (b *IconBrowser) renderFooter() string {
	if len(b.filteredGlyphs) == 0 {
		return ""
	}
	
	currentPage := b.currentPage + 1
	totalPages := (len(b.filteredGlyphs) + b.itemsPerPage - 1) / b.itemsPerPage
	selectedGlyph := ""
	
	if b.selectedIndex < len(b.filteredGlyphs) {
		glyph := b.filteredGlyphs[b.selectedIndex]
		selectedGlyph = fmt.Sprintf("Selected: %s (%s)", glyph.Name, glyph.Hex)
	}
	
	pageInfo := fmt.Sprintf("Page %d/%d", currentPage, totalPages)
	
	return lipgloss.JoinVertical(
		lipgloss.Left,
		selectedGlyph,
		pageInfo,
	)
}

// renderHelp renders help text
func (b *IconBrowser) renderHelp() string {
	if b.searchMode {
		return b.helpStyle.Render("Enter: apply search | Esc: cancel search | Backspace: delete char")
	}
	
	return b.helpStyle.Render("Arrow keys: navigate | Enter/Space: select | /: search | c: clear search | Esc: cancel")
}

// renderEmptyState renders empty state when no glyphs found
func (b *IconBrowser) renderEmptyState() string {
	if b.searchQuery != "" {
		message := fmt.Sprintf("No icons found matching '%s'", b.searchQuery)
		help := "Press 'c' to clear search or '/' to search again"
		return b.containerStyle.Width(b.width).Height(b.height).Render(
			lipgloss.JoinVertical(lipgloss.Center, message, "", help),
		)
	}
	
	return b.containerStyle.Width(b.width).Height(b.height).Render("No icons available")
}

// =============================================================================
// UTILITY METHODS
// =============================================================================

// truncateName truncates a glyph name to fit in grid cell
func (b *IconBrowser) truncateName(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}
	return name[:maxLen-1] + "…"
}

// =============================================================================
// PUBLIC INTERFACE
// =============================================================================

// Show displays the icon browser
func (b *IconBrowser) Show() {
	b.visible = true
}

// Hide conceals the icon browser
func (b *IconBrowser) Hide() {
	b.visible = false
	b.searchMode = false
}

// IsVisible returns whether the browser is visible
func (b *IconBrowser) IsVisible() bool {
	return b.visible
}

// SetOnSelection sets the selection callback
func (b *IconBrowser) SetOnSelection(callback func(glyph display.GlyphInfo)) {
	b.onSelection = callback
}

// SetOnCancel sets the cancellation callback
func (b *IconBrowser) SetOnCancel(callback func()) {
	b.onCancel = callback
}

// Resize updates the browser dimensions
func (b *IconBrowser) Resize(width, height int) {
	b.width = width
	b.height = height
	
	// Recalculate grid dimensions based on available space
	// Account for borders, padding, and other UI elements
	availableWidth := width - 6   // Account for container padding and borders
	availableHeight := height - 10 // Account for header, search, footer, help
	
	// Calculate optimal grid size
	cellWidth := 10  // Width of each glyph cell including borders
	cellHeight := 4  // Height of each glyph cell including borders
	
	b.columns = availableWidth / cellWidth
	if b.columns < 1 {
		b.columns = 1
	}
	if b.columns > 10 {
		b.columns = 10
	}
	
	b.rows = availableHeight / cellHeight
	if b.rows < 1 {
		b.rows = 1
	}
	if b.rows > 8 {
		b.rows = 8
	}
	
	// Update pagination
	b.updatePagination()
}

// GetSelectedGlyph returns the currently selected glyph
func (b *IconBrowser) GetSelectedGlyph() *display.GlyphInfo {
	if len(b.filteredGlyphs) > 0 && b.selectedIndex < len(b.filteredGlyphs) {
		glyph := b.filteredGlyphs[b.selectedIndex]
		return &glyph
	}
	return nil
}

// SetInitialSelection sets the initially selected icon by name
func (b *IconBrowser) SetInitialSelection(iconName string) {
	if iconName == "" {
		return
	}
	
	for i, glyph := range b.filteredGlyphs {
		if glyph.Name == iconName {
			b.selectedIndex = i
			b.updateCurrentPage()
			return
		}
	}
}