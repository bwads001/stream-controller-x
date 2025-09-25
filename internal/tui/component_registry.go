package tui

import (
	"fmt"
	"io"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/list"
)

// =============================================================================
// COMPONENT REGISTRY
// =============================================================================

// ComponentRegistry handles ONLY component lifecycle management
// All components are managed here - no direct dependencies between components
type ComponentRegistry struct {
	// List components
	pageList          list.Model
	appList           list.Model
	
	// Main content components
	buttonGrid        *ButtonGrid
	buttonDetails     *ButtonDetails
	buttonForm        *ButtonFormWrapper
	
	// Overlay components
	iconBrowser       *IconBrowserCoordinator
	helpSystem        *HelpSystem
	
	// Registry state
	initialized       bool
}

// NewComponentRegistry creates a new component registry
func NewComponentRegistry() *ComponentRegistry {
	return &ComponentRegistry{
		initialized: false,
	}
}

// =============================================================================
// INITIALIZATION
// =============================================================================

// Initialize creates all components with their dependencies
func (c *ComponentRegistry) Initialize(width, height int) {
	if c.initialized {
		return
	}

	// Create page list
	c.pageList = list.New([]list.Item{}, pageDelegate{}, 20, 10)
	c.pageList.Title = "Pages"
	c.pageList.SetShowStatusBar(false)
	c.pageList.SetShowPagination(false)
	c.pageList.SetFilteringEnabled(false)
	c.pageList.SetShowHelp(false)

	// Create app list
	c.appList = list.New([]list.Item{}, appDelegate{}, 20, 10)
	c.appList.Title = "Apps"
	c.appList.SetShowStatusBar(false)
	c.appList.SetShowPagination(false)
	c.appList.SetFilteringEnabled(false)
	c.appList.SetShowHelp(false)

	// Create button grid
	c.buttonGrid = NewButtonGrid()

	// Create button details
	c.buttonDetails = NewButtonDetails()

	// Create button form (using wrapper for integration)
	c.buttonForm = NewButtonFormWrapper()
	if err := c.buttonForm.Initialize(); err != nil {
		// Log error when logging system available - continue with limited functionality
	}

	// Create icon browser (will be implemented when glyph discovery is available)
	// c.iconBrowser = NewIconBrowserCoordinator()

	// Create help system
	c.helpSystem = NewHelpSystem()

	c.initialized = true
	c.Resize(width, height)
}

// =============================================================================
// COMPONENT ACCESSORS
// =============================================================================

// GetPageList returns the page list component
func (c *ComponentRegistry) GetPageList() list.Model {
	return c.pageList
}

// GetAppList returns the app list component
func (c *ComponentRegistry) GetAppList() list.Model {
	return c.appList
}

// GetButtonGrid returns the button grid component
func (c *ComponentRegistry) GetButtonGrid() *ButtonGrid {
	return c.buttonGrid
}

// GetButtonDetails returns the button details component
func (c *ComponentRegistry) GetButtonDetails() *ButtonDetails {
	return c.buttonDetails
}

// GetButtonForm returns the button form component
func (c *ComponentRegistry) GetButtonForm() *ButtonFormWrapper {
	return c.buttonForm
}

// GetIconBrowser returns the icon browser component
func (c *ComponentRegistry) GetIconBrowser() *IconBrowserCoordinator {
	return c.iconBrowser
}

// GetHelpSystem returns the help system component
func (c *ComponentRegistry) GetHelpSystem() *HelpSystem {
	return c.helpSystem
}

// =============================================================================
// COMPONENT UPDATES
// =============================================================================

// UpdateComponent updates a specific component based on focus
func (c *ComponentRegistry) UpdateComponent(focus FocusArea, msg tea.Msg) tea.Cmd {
	if !c.initialized {
		return nil
	}

	switch focus {
	case FocusPageList:
		var cmd tea.Cmd
		c.pageList, cmd = c.pageList.Update(msg)
		return cmd
		
	case FocusAppList:
		var cmd tea.Cmd
		c.appList, cmd = c.appList.Update(msg)
		return cmd
		
	case FocusButtonGrid:
		return c.buttonGrid.Update(msg)
		
	case FocusButtonDetails:
		return c.buttonDetails.Update(msg)
		
	case FocusForm:
		return c.buttonForm.Update(msg)
		
	case FocusIconBrowser:
		if c.iconBrowser != nil {
			c.iconBrowser.Update(msg)
		}
		return nil
		
	case FocusHelp:
		return c.helpSystem.Update(msg)
	}
	
	return nil
}

// =============================================================================
// LAYOUT MANAGEMENT
// =============================================================================

// Resize resizes all components to fit new dimensions
func (c *ComponentRegistry) Resize(width, height int) {
	if !c.initialized {
		return
	}

	// Calculate layout dimensions
	sidebarWidth := width / 4
	if sidebarWidth < 20 {
		sidebarWidth = 20
	}

	listHeight := (height - 6) / 2
	if listHeight < 5 {
		listHeight = 5
	}

	// Resize sidebar components
	c.pageList.SetWidth(sidebarWidth - 2)
	c.pageList.SetHeight(listHeight)
	c.appList.SetWidth(sidebarWidth - 2)
	c.appList.SetHeight(listHeight)

	// Resize main content area
	mainWidth := width - sidebarWidth - 2
	mainHeight := height - 4
	
	c.buttonGrid.Resize(mainWidth, mainHeight)
	c.buttonDetails.Resize(mainWidth, mainHeight)
	c.buttonForm.Resize(width, height)
	
	if c.iconBrowser != nil {
		// Icon browser uses full screen when active
		// c.iconBrowser.Resize(width, height)
	}
	
	c.helpSystem.Resize(width, height)
}

// =============================================================================
// DATA MANAGEMENT
// =============================================================================

// UpdatePageList updates the page list with new items
func (c *ComponentRegistry) UpdatePageList(items []list.Item) {
	if c.initialized {
		c.pageList.SetItems(items)
	}
}

// UpdateAppList updates the app list with new items
func (c *ComponentRegistry) UpdateAppList(items []list.Item) {
	if c.initialized {
		c.appList.SetItems(items)
	}
}

// =============================================================================
// STATE QUERIES
// =============================================================================

// IsInitialized returns whether components have been initialized
func (c *ComponentRegistry) IsInitialized() bool {
	return c.initialized
}

// =============================================================================
// LIST DELEGATES
// =============================================================================

// =============================================================================
// LIST ITEM TYPES
// =============================================================================

// PageItem represents a page in the page list
type PageItem struct {
	Name        string
	Description string
	ButtonCount int
}

// Implement list.Item interface
func (p PageItem) FilterValue() string {
	return p.Name
}

// AppItem represents an app in the app list
type AppItem struct {
	Name           string
	DetectWindow   string
	Activation     string
	ButtonCount    int
}

// Implement list.Item interface
func (a AppItem) FilterValue() string {
	return a.Name
}

// =============================================================================
// LIST DELEGATES
// =============================================================================

// Delegate types for lists
type pageDelegate struct{}
func (d pageDelegate) Height() int { return 1 }
func (d pageDelegate) Spacing() int { return 0 }
func (d pageDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d pageDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	page, ok := listItem.(PageItem)
	if !ok {
		return
	}

	selected := index == m.Index()
	if selected {
		fmt.Fprintf(w, "> %s (%d buttons)", page.Name, page.ButtonCount)
	} else {
		fmt.Fprintf(w, "  %s (%d buttons)", page.Name, page.ButtonCount)
	}
}

type appDelegate struct{}
func (d appDelegate) Height() int { return 1 }
func (d appDelegate) Spacing() int { return 0 }
func (d appDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d appDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	app, ok := listItem.(AppItem)
	if !ok {
		return
	}

	selected := index == m.Index()
	if selected {
		fmt.Fprintf(w, "> %s", app.Name)
	} else {
		fmt.Fprintf(w, "  %s", app.Name)
	}
}