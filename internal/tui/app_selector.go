package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// =============================================================================
// APP SELECTOR FIELD
// =============================================================================

// AppSelector implements VisualSelectorField for application selection
type AppSelector struct {
	// Field properties
	name         string
	label        string
	selectedApp  string
	required     bool
	focused      bool
	expanded     bool
	
	// App detection
	detector     *AppDetector
	allApps      []AppInfo
	filteredApps []AppInfo
	
	// Selection state
	selectedIndex int
	searchQuery   string
	searchMode    bool
	category      string
	
	// Display properties
	width        int
	height       int
	itemsPerPage int
	currentPage  int
	
	// Styling
	fieldStyle      lipgloss.Style
	focusedStyle    lipgloss.Style
	labelStyle      lipgloss.Style
	valueStyle      lipgloss.Style
	expandedStyle   lipgloss.Style
	itemStyle       lipgloss.Style
	selectedStyle   lipgloss.Style
	searchStyle     lipgloss.Style
	helpStyle       lipgloss.Style
}

// NewAppSelector creates a new app selector field
func NewAppSelector() *AppSelector {
	selector := &AppSelector{
		name:          "app",
		label:         "Application",
		selectedApp:   "",
		required:      false,
		focused:       false,
		expanded:      false,
		detector:      NewAppDetector(),
		selectedIndex: 0,
		searchQuery:   "",
		searchMode:    false,
		category:      "",
		width:         60,
		height:        20,
		itemsPerPage:  10,
		currentPage:   0,
		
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
			Padding(1),
			
		itemStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(50),
			
		selectedStyle: lipgloss.NewStyle().
			Padding(0, 1).
			Width(50).
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("170")),
			
		searchStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")).
			Bold(true),
			
		helpStyle: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Italic(true),
	}
	
	// Initialize app detection in background
	go func() {
		selector.detector.DiscoverApps()
		selector.allApps = selector.detector.GetAllApps()
		selector.filteredApps = selector.allApps
		selector.updatePagination()
	}()
	
	return selector
}

// =============================================================================
// VISUAL SELECTOR FIELD INTERFACE
// =============================================================================

// Update handles bubbletea messages
func (s *AppSelector) Update(msg tea.Msg) tea.Cmd {
	if !s.expanded {
		return nil
	}
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return s.handleKeyMessage(msg)
	}
	
	return nil
}

// View renders the app selector
func (s *AppSelector) View() string {
	if s.expanded {
		return s.renderExpandedView()
	}
	return s.renderCollapsedView()
}

// GetSelectedValue returns the selected application name
func (s *AppSelector) GetSelectedValue() interface{} {
	return s.selectedApp
}

// SetSelectedValue sets the selected application name
func (s *AppSelector) SetSelectedValue(value interface{}) {
	if str, ok := value.(string); ok {
		s.selectedApp = str
		// Find and select the app in the list
		for i, app := range s.filteredApps {
			if app.Name == str {
				s.selectedIndex = i
				s.updateCurrentPage()
				break
			}
		}
	}
}

// IsExpanded returns whether the selector is expanded
func (s *AppSelector) IsExpanded() bool {
	return s.expanded
}

// ShowSelector expands the application browser
func (s *AppSelector) ShowSelector() {
	s.expanded = true
	s.searchMode = false
	s.searchQuery = ""
	s.applyFilter()
}

// HideSelector collapses the application browser
func (s *AppSelector) HideSelector() {
	s.expanded = false
	s.searchMode = false
}

// SetFocused sets the focus state
func (s *AppSelector) SetFocused(focused bool) {
	s.focused = focused
}

// IsFocused returns the focus state
func (s *AppSelector) IsFocused() bool {
	return s.focused
}

// GetName returns the field name
func (s *AppSelector) GetName() string {
	return s.name
}

// GetLabel returns the field label
func (s *AppSelector) GetLabel() string {
	return s.label
}

// IsValid returns whether the field is valid
func (s *AppSelector) IsValid() bool {
	if s.required {
		return s.selectedApp != ""
	}
	return true
}

// SetRequired sets whether the field is required
func (s *AppSelector) SetRequired(required bool) {
	s.required = required
}

// =============================================================================
// KEY HANDLING
// =============================================================================

// handleKeyMessage processes keyboard input
func (s *AppSelector) handleKeyMessage(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	
	// Handle search mode
	if s.searchMode {
		return s.handleSearchInput(key)
	}
	
	// Handle navigation and actions
	switch key {
	case "esc":
		s.HideSelector()
		return nil
		
	case "enter", " ":
		return s.handleSelection()
		
	case "/":
		return s.startSearch()
		
	case "c":
		return s.clearSearch()
		
	case "t":
		return s.toggleCategory()
		
	case "up", "k":
		return s.moveUp()
		
	case "down", "j":
		return s.moveDown()
		
	case "home":
		return s.moveToStart()
		
	case "end":
		return s.moveToEnd()
		
	case "pgup":
		return s.previousPage()
		
	case "pgdn":
		return s.nextPage()
	}
	
	return nil
}

// handleSearchInput processes search input
func (s *AppSelector) handleSearchInput(key string) tea.Cmd {
	switch key {
	case "enter":
		s.searchMode = false
		return nil
		
	case "esc":
		s.searchMode = false
		s.searchQuery = ""
		s.applyFilter()
		return nil
		
	case "backspace":
		if len(s.searchQuery) > 0 {
			s.searchQuery = s.searchQuery[:len(s.searchQuery)-1]
			s.applyFilter()
		}
		return nil
		
	default:
		// Add character to search query
		if len(key) == 1 && key >= " " && key <= "~" {
			s.searchQuery += key
			s.applyFilter()
		}
		return nil
	}
}

// =============================================================================
// NAVIGATION
// =============================================================================

// moveUp moves selection up
func (s *AppSelector) moveUp() tea.Cmd {
	if s.selectedIndex > 0 {
		s.selectedIndex--
		s.updateCurrentPage()
	}
	return nil
}

// moveDown moves selection down
func (s *AppSelector) moveDown() tea.Cmd {
	if s.selectedIndex < len(s.filteredApps)-1 {
		s.selectedIndex++
		s.updateCurrentPage()
	}
	return nil
}

// moveToStart moves to first item
func (s *AppSelector) moveToStart() tea.Cmd {
	s.selectedIndex = 0
	s.currentPage = 0
	return nil
}

// moveToEnd moves to last item
func (s *AppSelector) moveToEnd() tea.Cmd {
	if len(s.filteredApps) > 0 {
		s.selectedIndex = len(s.filteredApps) - 1
		s.updateCurrentPage()
	}
	return nil
}

// nextPage moves to next page
func (s *AppSelector) nextPage() tea.Cmd {
	maxPage := (len(s.filteredApps) - 1) / s.itemsPerPage
	if s.currentPage < maxPage {
		s.currentPage++
		s.selectedIndex = s.currentPage * s.itemsPerPage
	}
	return nil
}

// previousPage moves to previous page
func (s *AppSelector) previousPage() tea.Cmd {
	if s.currentPage > 0 {
		s.currentPage--
		s.selectedIndex = s.currentPage * s.itemsPerPage
	}
	return nil
}

// =============================================================================
// ACTIONS
// =============================================================================

// handleSelection handles application selection
func (s *AppSelector) handleSelection() tea.Cmd {
	if len(s.filteredApps) > 0 && s.selectedIndex < len(s.filteredApps) {
		selectedApp := s.filteredApps[s.selectedIndex]
		s.selectedApp = selectedApp.Name
		s.HideSelector()
	}
	return nil
}

// startSearch enters search mode
func (s *AppSelector) startSearch() tea.Cmd {
	s.searchMode = true
	return nil
}

// clearSearch clears the search query
func (s *AppSelector) clearSearch() tea.Cmd {
	s.searchQuery = ""
	s.category = ""
	s.applyFilter()
	return nil
}

// toggleCategory cycles through categories
func (s *AppSelector) toggleCategory() tea.Cmd {
	categories := s.detector.GetCategories()
	if len(categories) == 0 {
		return nil
	}
	
	// Find current category index
	currentIndex := -1
	for i, cat := range categories {
		if cat == s.category {
			currentIndex = i
			break
		}
	}
	
	// Move to next category (or first if none selected)
	nextIndex := (currentIndex + 1) % (len(categories) + 1)
	if nextIndex == len(categories) {
		s.category = "" // No category filter
	} else {
		s.category = categories[nextIndex]
	}
	
	s.applyFilter()
	return nil
}

// applyFilter filters applications based on search and category
func (s *AppSelector) applyFilter() {
	if s.searchQuery == "" && s.category == "" {
		s.filteredApps = s.allApps
	} else if s.category != "" && s.searchQuery == "" {
		s.filteredApps = s.detector.GetAppsByCategory(s.category)
	} else if s.searchQuery != "" {
		s.filteredApps = s.detector.SearchApps(s.searchQuery)
		// Further filter by category if set
		if s.category != "" {
			var categoryFiltered []AppInfo
			for _, app := range s.filteredApps {
				if app.Category == s.category {
					categoryFiltered = append(categoryFiltered, app)
				}
			}
			s.filteredApps = categoryFiltered
		}
	}
	
	// Reset selection
	s.selectedIndex = 0
	s.currentPage = 0
	s.updatePagination()
}

// =============================================================================
// PAGINATION
// =============================================================================

// updateCurrentPage updates current page based on selected index
func (s *AppSelector) updateCurrentPage() {
	s.currentPage = s.selectedIndex / s.itemsPerPage
}

// updatePagination recalculates pagination
func (s *AppSelector) updatePagination() {
	if len(s.filteredApps) == 0 {
		return
	}
	
	// Ensure selected index is valid
	if s.selectedIndex >= len(s.filteredApps) {
		s.selectedIndex = len(s.filteredApps) - 1
	}
	if s.selectedIndex < 0 {
		s.selectedIndex = 0
	}
	
	s.updateCurrentPage()
}

// =============================================================================
// RENDERING
// =============================================================================

// renderCollapsedView renders the collapsed field view
func (s *AppSelector) renderCollapsedView() string {
	// Prepare display value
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

// renderExpandedView renders the expanded browser view
func (s *AppSelector) renderExpandedView() string {
	if len(s.filteredApps) == 0 {
		return s.renderEmptyState()
	}
	
	// Build components
	header := s.renderHeader()
	search := s.renderSearchBar()
	appList := s.renderAppList()
	footer := s.renderFooter()
	help := s.renderHelp()
	
	// Combine components
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		search,
		"",
		appList,
		"",
		footer,
		help,
	)
	
	return s.expandedStyle.Width(s.width).Height(s.height).Render(content)
}

// renderHeader renders the browser header
func (s *AppSelector) renderHeader() string {
	title := "Select Application"
	stats := fmt.Sprintf("(%d apps)", len(s.filteredApps))
	categoryInfo := ""
	
	if s.category != "" {
		categoryInfo = fmt.Sprintf(" - Category: %s", s.category)
	}
	
	return s.labelStyle.Render(title + " " + stats + categoryInfo)
}

// renderSearchBar renders the search input
func (s *AppSelector) renderSearchBar() string {
	prompt := "Search: "
	query := s.searchQuery
	cursor := ""
	
	if s.searchMode {
		cursor = "█"
		prompt = "Search (active): "
	}
	
	searchText := prompt + query + cursor
	return s.searchStyle.Render(searchText)
}

// renderAppList renders the application list
func (s *AppSelector) renderAppList() string {
	start := s.currentPage * s.itemsPerPage
	end := start + s.itemsPerPage
	if end > len(s.filteredApps) {
		end = len(s.filteredApps)
	}
	
	var items []string
	
	for i := start; i < end; i++ {
		app := s.filteredApps[i]
		selected := i == s.selectedIndex
		
		// Format app entry
		name := app.Name
		if len(name) > 30 {
			name = name[:27] + "..."
		}
		
		category := fmt.Sprintf("[%s]", app.Category)
		content := fmt.Sprintf("%-30s %s", name, category)
		
		if app.Description != "" && len(app.Description) < 40 {
			content += fmt.Sprintf("\n  %s", app.Description)
		}
		
		// Apply styling
		if selected {
			items = append(items, s.selectedStyle.Render(content))
		} else {
			items = append(items, s.itemStyle.Render(content))
		}
	}
	
	return lipgloss.JoinVertical(lipgloss.Left, items...)
}

// renderFooter renders pagination and selection info
func (s *AppSelector) renderFooter() string {
	if len(s.filteredApps) == 0 {
		return ""
	}
	
	currentPage := s.currentPage + 1
	totalPages := (len(s.filteredApps) + s.itemsPerPage - 1) / s.itemsPerPage
	
	pageInfo := fmt.Sprintf("Page %d/%d", currentPage, totalPages)
	
	selectedInfo := ""
	if s.selectedIndex < len(s.filteredApps) {
		app := s.filteredApps[s.selectedIndex]
		selectedInfo = fmt.Sprintf("Selected: %s (%s)", app.Name, app.Executable)
	}
	
	return lipgloss.JoinVertical(
		lipgloss.Left,
		selectedInfo,
		pageInfo,
	)
}

// renderHelp renders help text
func (s *AppSelector) renderHelp() string {
	if s.searchMode {
		return s.helpStyle.Render("Enter: apply search | Esc: cancel search | Backspace: delete char")
	}
	
	return s.helpStyle.Render("↑↓: navigate | Enter: select | /: search | c: clear | t: toggle category | Esc: cancel")
}

// renderEmptyState renders empty state
func (s *AppSelector) renderEmptyState() string {
	message := "No applications found"
	if s.searchQuery != "" {
		message = fmt.Sprintf("No applications matching '%s'", s.searchQuery)
	}
	
	help := "Press 'c' to clear filters or '/' to search again"
	return s.expandedStyle.Width(s.width).Height(s.height).Render(
		lipgloss.JoinVertical(lipgloss.Center, message, "", help),
	)
}

// getDisplayValue returns the display value for the field
func (s *AppSelector) getDisplayValue() string {
	if s.selectedApp == "" {
		if s.required {
			return "(required)"
		}
		return "(no application selected)"
	}
	return s.selectedApp
}

// =============================================================================
// PUBLIC INTERFACE
// =============================================================================

// Resize updates the selector dimensions
func (s *AppSelector) Resize(width, height int) {
	s.width = width - 4
	s.height = height - 4
	s.itemsPerPage = (height - 10) / 3 // Account for header, search, footer
	if s.itemsPerPage < 1 {
		s.itemsPerPage = 1
	}
	s.updatePagination()
}

// GetSelectedExecutable returns the executable path of selected app
func (s *AppSelector) GetSelectedExecutable() string {
	if app := s.detector.GetAppByName(s.selectedApp); app != nil {
		return app.Executable
	}
	return ""
}

// RefreshApps refreshes the application list
func (s *AppSelector) RefreshApps() {
	go func() {
		s.detector.DiscoverApps()
		s.allApps = s.detector.GetAllApps()
		s.applyFilter()
	}()
}