package tui

// =============================================================================
// FOCUS AREA DEFINITIONS
// =============================================================================

// FocusArea represents different UI areas that can have focus
type FocusArea int

const (
	FocusPageList    FocusArea = iota // Left sidebar - page selection
	FocusAppList                      // Left sidebar - app selection  
	FocusButtonGrid                   // Main area - button grid
	FocusButtonDetails               // Main area - button details view
	FocusForm                        // Form editing overlay
	FocusIconBrowser                 // Icon selection overlay
	FocusHelp                        // Help overlay
)

// String returns the string representation of a focus area
func (f FocusArea) String() string {
	switch f {
	case FocusPageList:
		return "page_list"
	case FocusAppList:
		return "app_list"
	case FocusButtonGrid:
		return "button_grid"
	case FocusButtonDetails:
		return "button_details"
	case FocusForm:
		return "form"
	case FocusIconBrowser:
		return "icon_browser"
	case FocusHelp:
		return "help"
	default:
		return "unknown"
	}
}

// =============================================================================
// FOCUS MANAGER
// =============================================================================

// FocusManager handles focus transitions between UI areas
type FocusManager struct {
	currentFocus  FocusArea
	previousFocus FocusArea
	focusStack    []FocusArea // For overlay management
}

// NewFocusManager creates a new focus manager
func NewFocusManager() *FocusManager {
	return &FocusManager{
		currentFocus:  FocusPageList,
		previousFocus: FocusPageList,
		focusStack:    make([]FocusArea, 0),
	}
}

// =============================================================================
// FOCUS CONTROL
// =============================================================================

// SetFocus changes the current focus area
func (f *FocusManager) SetFocus(area FocusArea) {
	f.previousFocus = f.currentFocus
	f.currentFocus = area
}

// GetCurrentFocus returns the current focus area
func (f *FocusManager) GetCurrentFocus() FocusArea {
	return f.currentFocus
}

// GetPreviousFocus returns the previous focus area
func (f *FocusManager) GetPreviousFocus() FocusArea {
	return f.previousFocus
}

// =============================================================================
// NAVIGATION LOGIC
// =============================================================================

// NavigateNext moves focus to the next logical area (only sidebar lists)
func (f *FocusManager) NavigateNext() {
	switch f.currentFocus {
	case FocusPageList:
		f.SetFocus(FocusAppList)
	case FocusAppList:
		f.SetFocus(FocusPageList) // Wrap back to pages
	case FocusButtonGrid, FocusButtonDetails:
		// When in main area, tab goes back to sidebar
		f.SetFocus(FocusPageList)
	default:
		// For overlays, stay in current focus
	}
}

// NavigatePrevious moves focus to the previous logical area (only sidebar lists)
func (f *FocusManager) NavigatePrevious() {
	switch f.currentFocus {
	case FocusPageList:
		f.SetFocus(FocusAppList) // Wrap to apps
	case FocusAppList:
		f.SetFocus(FocusPageList)
	case FocusButtonGrid, FocusButtonDetails:
		// When in main area, shift-tab goes to apps
		f.SetFocus(FocusAppList)
	default:
		// For overlays, stay in current focus
	}
}

// =============================================================================
// OVERLAY MANAGEMENT
// =============================================================================

// PushFocus pushes current focus onto stack and sets new focus (for overlays)
func (f *FocusManager) PushFocus(area FocusArea) {
	f.focusStack = append(f.focusStack, f.currentFocus)
	f.SetFocus(area)
}

// PopFocus restores focus from stack (when closing overlays)
func (f *FocusManager) PopFocus() FocusArea {
	if len(f.focusStack) > 0 {
		// Pop the last focus from stack
		lastIndex := len(f.focusStack) - 1
		restoredFocus := f.focusStack[lastIndex]
		f.focusStack = f.focusStack[:lastIndex]
		
		f.SetFocus(restoredFocus)
		return restoredFocus
	}
	
	// If no stack, default to page list
	f.SetFocus(FocusPageList)
	return FocusPageList
}

// HasFocusStack returns whether there are stacked focus areas
func (f *FocusManager) HasFocusStack() bool {
	return len(f.focusStack) > 0
}

// =============================================================================
// SPECIFIC FOCUS TRANSITIONS
// =============================================================================

// FocusButtonGrid switches focus to the button grid (when a page is selected)
func (f *FocusManager) FocusButtonGrid() {
	f.SetFocus(FocusButtonGrid)
}

// FocusButtonDetails switches focus to button details
func (f *FocusManager) FocusButtonDetails() {
	f.SetFocus(FocusButtonDetails)
}

// FocusForm activates form editing mode
func (f *FocusManager) FocusForm() {
	f.PushFocus(FocusForm)
}

// FocusIconBrowser activates icon browser mode
func (f *FocusManager) FocusIconBrowser() {
	f.PushFocus(FocusIconBrowser)
}

// FocusHelp activates help overlay
func (f *FocusManager) FocusHelp() {
	f.PushFocus(FocusHelp)
}

// ExitOverlay closes current overlay and restores previous focus
func (f *FocusManager) ExitOverlay() {
	if f.IsOverlayActive() {
		f.PopFocus()
	}
}

// =============================================================================
// STATE QUERIES
// =============================================================================

// IsOverlayActive returns whether an overlay is currently active
func (f *FocusManager) IsOverlayActive() bool {
	return f.currentFocus == FocusForm || 
		   f.currentFocus == FocusIconBrowser || 
		   f.currentFocus == FocusHelp
}

// IsSidebarActive returns whether sidebar areas have focus
func (f *FocusManager) IsSidebarActive() bool {
	return f.currentFocus == FocusPageList || f.currentFocus == FocusAppList
}

// IsMainAreaActive returns whether main content areas have focus
func (f *FocusManager) IsMainAreaActive() bool {
	return f.currentFocus == FocusButtonGrid || f.currentFocus == FocusButtonDetails
}

// IsFormActive returns whether form is currently active
func (f *FocusManager) IsFormActive() bool {
	return f.currentFocus == FocusForm
}

// IsIconBrowserActive returns whether icon browser is currently active
func (f *FocusManager) IsIconBrowserActive() bool {
	return f.currentFocus == FocusIconBrowser
}

// IsHelpActive returns whether help is currently active
func (f *FocusManager) IsHelpActive() bool {
	return f.currentFocus == FocusHelp
}