package daemon

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bryan/stream-controller-x/pkg/config"
	"github.com/bryan/stream-controller-x/pkg/device"
	"github.com/bryan/stream-controller-x/pkg/display"
	"github.com/bryan/stream-controller-x/pkg/actions"
)

// Daemon manages the Stream Controller device and handles events
type Daemon struct {
	config      *config.Config
	controller  *device.Controller
	currentPage int
	pages       []*config.PageConfig
	ticker      *time.Ticker
	stopChan    chan bool
	mu          sync.Mutex
}

// New creates a new daemon instance
func New(cfg *config.Config) (*Daemon, error) {
	return &Daemon{
		config:      cfg,
		currentPage: 0,
	}, nil
}

// Start initializes the device and starts event handling
func (d *Daemon) Start() error {
	log.Println("Connecting to Razer Stream Controller...")
	
	controller, err := device.New()
	if err != nil {
		return fmt.Errorf("failed to connect to device: %v", err)
	}
	d.controller = controller

	// Load pages from config
	if err := d.loadPages(); err != nil {
		return fmt.Errorf("failed to load pages: %v", err)
	}
	
	// Set up button handlers
	d.setupButtonHandlers()
	
	// Display the first page
	if err := d.displayCurrentPage(); err != nil {
		return fmt.Errorf("failed to display initial page: %v", err)
	}

	// Start ticker for dynamic content updates (clock, date, etc.)
	d.startTicker()

	log.Printf("Device ready - loaded %d pages", len(d.pages))
	return nil
}

// loadPages loads pages from configuration
func (d *Daemon) loadPages() error {
	d.pages = make([]*config.PageConfig, len(d.config.Pages))
	for i := range d.config.Pages {
		d.pages[i] = &d.config.Pages[i]
	}
	
	for i, page := range d.pages {
		buttonCount := len(page.Buttons)
		log.Printf("Loaded page: %s (%d buttons)", page.Name, buttonCount)
		
		if i == 0 && buttonCount == 0 {
			log.Println("Warning: First page has no buttons configured")
		}
	}
	
	return nil
}

// setupButtonHandlers configures button event handling
func (d *Daemon) setupButtonHandlers() {
	d.controller.OnButtonPress(func(button int, pressed bool) {
		if !pressed {
			return // Only handle button press events
		}
		
		d.mu.Lock()
		defer d.mu.Unlock()
		
		if d.currentPage >= len(d.pages) {
			log.Printf("Invalid page index: %d", d.currentPage)
			return
		}
		
		page := d.pages[d.currentPage]
		buttonConfig, exists := page.Buttons[button]
		if !exists {
			log.Printf("No configuration for button %d on page '%s'", button, page.Name)
			return
		}
		
		log.Printf("Button %d pressed: %s (%s)", button, buttonConfig.Label, buttonConfig.Type)
		
		if err := d.executeButtonAction(button, &buttonConfig); err != nil {
			log.Printf("Failed to execute button %d action: %v", button, err)
		}
	})
}

// executeButtonAction executes the action for a button
func (d *Daemon) executeButtonAction(buttonIndex int, button *config.ButtonConfig) error {
	switch button.Type {
	case "command":
		return actions.ExecuteCommand(button.Command, button.Args)
	case "keyboard":
		return actions.SendKeyboardInput(button.Keys)
	case "page_nav":
		return d.handlePageNavigation(button.PageAction, button.PageTarget)
	case "clock", "date", "text":
		// These are display-only buttons, no action needed
		return nil
	default:
		return fmt.Errorf("unknown button type: %s", button.Type)
	}
}

// handlePageNavigation handles page navigation
func (d *Daemon) handlePageNavigation(action string, target int) error {
	switch action {
	case "next":
		newPage := (d.currentPage + 1) % len(d.pages)
		return d.switchToPage(newPage)
	case "prev":
		newPage := (d.currentPage - 1 + len(d.pages)) % len(d.pages)
		return d.switchToPage(newPage)
	case "goto":
		if target >= 0 && target < len(d.pages) {
			return d.switchToPage(target)
		}
		return fmt.Errorf("page not found: %d", target)
	default:
		return fmt.Errorf("unknown page action: %s", action)
	}
}

// switchToPage switches to a different page
func (d *Daemon) switchToPage(pageIndex int) error {
	if pageIndex < 0 || pageIndex >= len(d.pages) {
		return fmt.Errorf("invalid page index: %d", pageIndex)
	}
	
	d.currentPage = pageIndex
	log.Printf("Switching to page: %s", d.pages[pageIndex].Name)
	return d.displayCurrentPage()
}

// displayCurrentPage renders the current page to the device
func (d *Daemon) displayCurrentPage() error {
	if d.currentPage >= len(d.pages) {
		return fmt.Errorf("invalid page index: %d", d.currentPage)
	}
	
	page := d.pages[d.currentPage]
	
	// Clear all buttons first
	if err := d.controller.Display().ClearAll(); err != nil {
		return fmt.Errorf("failed to clear display: %v", err)
	}
	
	// Draw each configured button
	for buttonIndex, button := range page.Buttons {
		switch button.Type {
		case "clock", "date":
			text := display.FormatTime(button.Format)
			if button.Type == "date" && button.Format == "" {
				text = display.FormatTime("date")
			}
			
			opts := display.DefaultTextOptions()
			opts.Color = button.TextColor.ToColor()
			opts.Background = button.BgColor.ToColor()
			opts.Centered = true
			opts.Size = 24
			
			if err := d.controller.Display().DrawButtonTextWithOptions(buttonIndex, text, &opts); err != nil {
				log.Printf("Failed to draw %s button %d: %v", button.Type, buttonIndex, err)
			}
		case "text":
			opts := display.DefaultTextOptions()
			opts.Color = button.TextColor.ToColor()
			opts.Background = button.BgColor.ToColor()
			opts.Centered = true
			opts.Size = 24
			
			if err := d.controller.Display().DrawButtonTextWithOptions(buttonIndex, button.Label, &opts); err != nil {
				log.Printf("Failed to draw text button %d: %v", buttonIndex, err)
			}
		default:
			// Regular icon buttons
			if err := d.controller.Display().DrawButtonIcon(buttonIndex, button.Icon); err != nil {
				log.Printf("Failed to draw button %d: %v", buttonIndex, err)
			}
		}
	}
	
	return nil
}

// startTicker starts the ticker for updating dynamic content
func (d *Daemon) startTicker() {
	d.stopChan = make(chan bool)
	d.ticker = time.NewTicker(1 * time.Minute)
	
	go func() {
		for {
			select {
			case <-d.ticker.C:
				d.updateDynamicButtons()
			case <-d.stopChan:
				return
			}
		}
	}()
}

// updateDynamicButtons updates buttons with dynamic content (clock, date, text)
func (d *Daemon) updateDynamicButtons() {
	d.mu.Lock()
	defer d.mu.Unlock()
	
	log.Println("Ticker update: checking for dynamic buttons to update")
	if d.currentPage >= len(d.pages) {
		return
	}
	
	page := d.pages[d.currentPage]
	
	for buttonIndex, button := range page.Buttons {
		switch button.Type {
		case "clock", "date":
			text := display.FormatTime(button.Format)
			if button.Type == "date" && button.Format == "" {
				text = display.FormatTime("date")
			}
			
			opts := display.DefaultTextOptions()
			opts.Color = button.TextColor.ToColor()
			opts.Background = button.BgColor.ToColor()
			opts.Centered = true
			opts.Size = 24
			
			err := d.controller.Display().DrawButtonTextWithOptions(buttonIndex, text, &opts)
			if err != nil {
				log.Printf("Failed to update dynamic button %d: %v", buttonIndex, err)
			}
		case "text":
			// Static text buttons don't need updates, but we could add variables later
			if button.Label != "" {
				opts := display.DefaultTextOptions()
				opts.Color = button.TextColor.ToColor()
				opts.Background = button.BgColor.ToColor()
				opts.Centered = true
				opts.Size = 24
				
				err := d.controller.Display().DrawButtonTextWithOptions(buttonIndex, button.Label, &opts)
				if err != nil {
					log.Printf("Failed to update text button %d: %v", buttonIndex, err)
				}
			}
		}
	}
}

// Close shuts down the daemon
func (d *Daemon) Close() error {
	// Stop the ticker
	if d.ticker != nil {
		d.ticker.Stop()
	}
	if d.stopChan != nil {
		close(d.stopChan)
	}
	
	if d.controller != nil {
		return d.controller.Close()
	}
	return nil
}