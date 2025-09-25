package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/bryan/stream-controller-x/pkg/config"
)

// App represents the main TUI application
type App struct {
	program          *tea.Program
	cleanOrchestrator *CleanOrchestrator
	config           *config.Config
}

// NewApp creates a new TUI application
func NewApp(cfg *config.Config) *App {
	return &App{
		config: cfg,
	}
}

// Run starts the TUI application
func Run(cfg *config.Config) error {
	app := NewApp(cfg)
	return app.Start()
}

// Start initializes and runs the TUI using clean architecture
func (a *App) Start() error {
	// Get config path - use default if not specified
	configPath := config.GetConfigPath()

	// Create the clean orchestrator with clean architecture services
	var err error
	a.cleanOrchestrator, err = NewCleanOrchestrator(configPath)
	if err != nil {
		return err
	}

	// Create the bubbletea program
	a.program = tea.NewProgram(
		a.cleanOrchestrator,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	// Run the program
	_, err = a.program.Run()
	return err
}

// Stop gracefully shuts down the TUI
func (a *App) Stop() {
	if a.program != nil {
		a.program.Kill()
	}
}

// SendMessage sends a custom message to the TUI
func (a *App) SendMessage(msg tea.Msg) {
	if a.program != nil {
		a.program.Send(msg)
	}
}

// Quit requests the TUI to quit
func (a *App) Quit() {
	a.SendMessage(tea.Quit())
}