# Stream Controller X - Clean Architecture Design

## Executive Summary

Based on official Bubble Tea patterns and daemon integration best practices, this document defines our clean architecture that properly separates the TUI configuration interface from the hardware daemon service.

## Core Architecture Principles

### 1. **Official Bubble Tea Patterns**
- **Tree of Models**: Root model acts as message router, child models for components
- **Message-Driven**: All state changes via `tea.Msg`, commands for async operations
- **Single Responsibility**: Each model handles one specific concern
- **Functional Updates**: State changes only in `Update()`, returned immediately

### 2. **Dual-Mode Operation**
- **TUI Mode**: Interactive configuration interface
- **Daemon Mode**: Background hardware service
- **Clean Separation**: Shared domain logic, separate presentation layers

### 3. **Domain-Driven Design**
- **Config Domain**: Button configurations, pages, apps
- **Device Domain**: Hardware communication, display rendering
- **UI Domain**: TUI components, forms, navigation

---

# CLEAN ARCHITECTURE LAYERS

## Layer 1: Domain (Core Business Logic)
**Dependencies**: None - Pure business logic

```go
// Domain Events - Core business events
type DomainEvent interface {
    Type() string
    Timestamp() time.Time
}

type ButtonConfiguredEvent struct {
    PageID      string
    ButtonIndex int
    Config      ButtonConfig
    timestamp   time.Time
}

// Domain Services - Business logic
type ConfigService interface {
    GetPage(id string) (*Page, error)
    UpdateButton(pageID string, buttonIndex int, config ButtonConfig) error
    ValidateConfig(config ButtonConfig) []ValidationError
    MigrateFromOldLocation(oldPath, newPath string) error
}

type DeviceService interface {
    UpdateButtonDisplay(buttonIndex int, config ButtonConfig) error
    SetBrightness(level int) error
    GetDeviceInfo() (*DeviceInfo, error)
}
```

## Layer 2: Application (Use Cases & Coordination)
**Dependencies**: Domain layer only

```go
// Application Commands - Use case actions
type Command interface {
    Execute(ctx context.Context) error
    Description() string
}

type EditButtonCommand struct {
    configService ConfigService
    deviceService DeviceService // Optional - only for live preview
    pageID        string
    buttonIndex   int
    newConfig     ButtonConfig
}

func (c *EditButtonCommand) Execute(ctx context.Context) error {
    // 1. Validate config
    if errors := c.configService.ValidateConfig(c.newConfig); len(errors) > 0 {
        return fmt.Errorf("validation failed: %v", errors)
    }

    // 2. Update configuration
    if err := c.configService.UpdateButton(c.pageID, c.buttonIndex, c.newConfig); err != nil {
        return err
    }

    // 3. Update device if available (TUI with live preview)
    if c.deviceService != nil {
        c.deviceService.UpdateButtonDisplay(c.buttonIndex, c.newConfig)
    }

    return nil
}

// Application Services - Coordination layer
type ConfigurationApp interface {
    EditButton(pageID string, buttonIndex int, config ButtonConfig) error
    CreatePage(name, description string) error
    DeleteButton(pageID string, buttonIndex int) error
    GetAvailableIcons() []IconInfo
}

type DeviceControlApp interface {
    StartDaemon() error
    StopDaemon() error
    GetDeviceStatus() (*DeviceStatus, error)
}
```

## Layer 3: Infrastructure (Data & External Systems)
**Dependencies**: Domain layer interfaces

```go
// Repository Implementations
type FileConfigRepository struct {
    configPath string
    config     *Config
    mutex      sync.RWMutex
}

func (r *FileConfigRepository) GetPage(id string) (*Page, error) {
    r.mutex.RLock()
    defer r.mutex.RUnlock()

    for i, page := range r.config.Pages {
        if page.Name == id {
            return &r.config.Pages[i], nil
        }
    }
    return nil, ErrPageNotFound
}

func (r *FileConfigRepository) Save() error {
    r.mutex.Lock()
    defer r.mutex.Unlock()

    return config.SaveConfig(r.config, r.configPath)
}

// Device Implementation
type StreamControllerDevice struct {
    controller *device.Controller
}

func (d *StreamControllerDevice) UpdateButtonDisplay(buttonIndex int, config ButtonConfig) error {
    return d.controller.Display().DrawButtonIcon(buttonIndex, config.Icon)
}
```

## Layer 4: Presentation (UI & External Interfaces)

### 4A: TUI Presentation (Bubble Tea)
**Dependencies**: Application layer

```go
// Root Model - Message Router (Official Bubble Tea Pattern)
type RootModel struct {
    // Application services
    configApp ConfigurationApp

    // Child models (tree of models pattern)
    pageList    *PageListModel
    buttonGrid  *ButtonGridModel
    buttonForm  *ButtonFormModel
    iconBrowser *IconBrowserModel

    // Navigation state
    currentFocus ComponentType
    width, height int
}

func (m RootModel) Init() tea.Cmd {
    return tea.Batch(
        m.pageList.Init(),
        m.buttonGrid.Init(),
        m.buttonForm.Init(),
        m.iconBrowser.Init(),
    )
}

func (m RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {

    case tea.KeyMsg:
        return m.handleKeypress(msg)

    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height
        return m, m.resizeChildren()

    case PageSelectedMsg:
        // Route to button grid
        return m, m.buttonGrid.LoadPage(msg.PageID)

    case ButtonEditRequestMsg:
        // Route to button form
        return m, m.buttonForm.EditButton(msg.PageID, msg.ButtonIndex)

    case CommandExecuteMsg:
        // Execute application command
        return m, tea.Cmd(func() tea.Msg {
            if err := msg.Command.Execute(context.Background()); err != nil {
                return ErrorMsg{Error: err}
            }
            return SuccessMsg{Message: msg.Command.Description() + " completed"}
        })

    default:
        // Route to appropriate child model based on focus
        return m.routeToChild(msg)
    }
}

// Child Model Example - Button Grid
type ButtonGridModel struct {
    configApp    ConfigurationApp
    currentPage  *Page
    selectedBtn  int
    buttons      []ButtonViewModel
    width, height int
}

func (m ButtonGridModel) Update(msg tea.Msg) (ButtonGridModel, tea.Cmd) {
    switch msg := msg.(type) {
    case PageLoadedMsg:
        m.currentPage = msg.Page
        m.buttons = m.createButtonViewModels()
        return m, nil

    case tea.KeyMsg:
        switch msg.String() {
        case "enter":
            // Request button edit
            return m, func() tea.Msg {
                return ButtonEditRequestMsg{
                    PageID: m.currentPage.ID,
                    ButtonIndex: m.selectedBtn,
                }
            }
        case "up", "down", "left", "right":
            m.selectedBtn = m.calculateNewSelection(msg.String())
            return m, nil
        }
    }
    return m, nil
}
```

### 4B: Daemon Presentation
**Dependencies**: Application layer

```go
// Daemon Service - Background hardware control
type DaemonService struct {
    deviceApp DeviceControlApp
    configApp ConfigurationApp

    stopChan  chan struct{}
    wg        sync.WaitGroup
}

func (d *DaemonService) Start() error {
    d.stopChan = make(chan struct{})

    // Start device control loop
    d.wg.Add(1)
    go d.deviceControlLoop()

    // Start config monitoring
    d.wg.Add(1)
    go d.configMonitorLoop()

    return nil
}

func (d *DaemonService) deviceControlLoop() {
    defer d.wg.Done()

    ticker := time.NewTicker(100 * time.Millisecond)
    defer ticker.Stop()

    for {
        select {
        case <-d.stopChan:
            return
        case <-ticker.C:
            // Handle device events, button presses, etc.
            d.processDeviceEvents()
        }
    }
}
```

---

# MESSAGE ARCHITECTURE

## Official Bubble Tea Message Patterns

### 1. **Domain Messages** (Business Events)
```go
type PageSelectedMsg struct {
    PageID string
}

type ButtonEditRequestMsg struct {
    PageID      string
    ButtonIndex int
}

type ConfigChangedMsg struct {
    ChangeType string // "button_updated", "page_added", etc.
    Data       interface{}
}
```

### 2. **Command Messages** (Actions to Execute)
```go
type CommandExecuteMsg struct {
    Command Command
}

type AsyncCommandMsg struct {
    Command Command
    OnSuccess func(interface{}) tea.Msg
    OnError   func(error) tea.Msg
}
```

### 3. **UI Messages** (Navigation & Display)
```go
type FocusComponentMsg struct {
    Component ComponentType
}

type ShowErrorMsg struct {
    Error   error
    Context string
}

type ShowSuccessMsg struct {
    Message string
}
```

### 4. **System Messages** (Lifecycle)
```go
type ShutdownRequestMsg struct{}

type ConfigMigrationCompleteMsg struct {
    OldPath string
    NewPath string
}
```

---

# INTEGRATION ARCHITECTURE

## TUI + Daemon Integration Patterns

### Pattern 1: **Separate Processes** (Recommended)
```bash
# Daemon mode (background)
./stream-controller-x --daemon

# TUI mode (configuration)
./stream-controller-x --ui

# Default mode (interactive daemon)
./stream-controller-x
```

**Benefits:**
- Clean separation of concerns
- TUI can configure daemon while it's running
- Independent lifecycle management
- Easier testing and debugging

### Pattern 2: **Shared Services** (Current Approach)
```go
// main.go - Mode switching
func main() {
    // Shared application services
    configApp := app.NewConfigurationApp(configRepo, eventBus)
    deviceApp := app.NewDeviceControlApp(deviceService)

    switch mode {
    case "daemon":
        daemon := daemon.New(deviceApp, configApp)
        daemon.Start()

    case "ui", "tui":
        opts := []tea.ProgramOption{}
        if !isatty.IsTerminal(os.Stdout.Fd()) {
            opts = append(opts, tea.WithoutRenderer())
        }

        tuiApp := tui.NewRootModel(configApp, deviceApp)
        program := tea.NewProgram(tuiApp, opts...)
        program.Run()

    default:
        // Interactive mode - both daemon and TUI
        runInteractive(deviceApp, configApp)
    }
}
```

---

# TESTING ARCHITECTURE

## Testable Design Patterns

### 1. **Domain Layer Testing**
```go
func TestConfigService_UpdateButton(t *testing.T) {
    // Pure unit tests - no dependencies
    configService := NewConfigService(mockRepo)

    err := configService.UpdateButton("main", 0, validButtonConfig)
    assert.NoError(t, err)
}
```

### 2. **Application Layer Testing**
```go
func TestEditButtonCommand(t *testing.T) {
    mockConfigService := &MockConfigService{}
    mockDeviceService := &MockDeviceService{}

    cmd := NewEditButtonCommand(mockConfigService, mockDeviceService, "main", 0, config)

    err := cmd.Execute(context.Background())
    assert.NoError(t, err)
    assert.True(t, mockConfigService.UpdateButtonCalled)
}
```

### 3. **TUI Model Testing**
```go
func TestButtonGridModel_Update(t *testing.T) {
    model := NewButtonGridModel(mockConfigApp)

    updatedModel, cmd := model.Update(PageSelectedMsg{PageID: "main"})

    assert.Equal(t, "main", updatedModel.currentPage.ID)
    assert.NotNil(t, cmd)
}
```

---

# MIGRATION STRATEGY

## Phase 1: Extract Domain Layer (1-2 days)
```go
// Create clean domain interfaces
internal/domain/
├── config/
│   ├── service.go      // ConfigService interface
│   ├── repository.go   // ConfigRepository interface
│   └── events.go       // Domain events
├── device/
│   ├── service.go      // DeviceService interface
│   └── models.go       // Device domain models
└── primitives/
    ├── errors.go       // Domain errors
    ├── events.go       // Domain events and event bus interface
    └── event_bus.go    // Event bus implementations
```

## Phase 2: Extract Application Layer (2-3 days)
```go
// Create application services and commands
internal/application/
├── config/
│   ├── service.go      // ConfigurationApp implementation
│   └── commands/
│       ├── edit_button.go
│       ├── create_page.go
│       └── migrate_config.go
├── device/
│   └── service.go      // DeviceControlApp implementation
└── commands/
    ├── command.go      // Command interface and executor
    └── base_command.go // Base command implementations
```

## Phase 3: Refactor TUI Layer (2-3 days)
```go
// Create clean Bubble Tea architecture
internal/tui/
├── root_model.go       // Message router
├── models/
│   ├── page_list.go
│   ├── button_grid.go
│   ├── button_form.go
│   └── icon_browser.go
├── messages/
│   ├── domain.go       // Business messages
│   ├── ui.go          // UI messages
│   └── commands.go    // Command messages
└── components/
    ├── status_bar.go
    └── help_view.go
```

## Phase 4: Integration Testing (1-2 days)
- End-to-end scenarios
- TUI + daemon integration
- Config migration testing
- Error handling validation

---

# SUCCESS METRICS

## Architecture Quality
- [ ] **Single Responsibility**: Each component has one clear purpose
- [ ] **Testability**: All layers can be unit tested independently
- [ ] **Official Patterns**: Follows Bubble Tea tree-of-models pattern
- [ ] **Clean Dependencies**: Domain → Application → Infrastructure/Presentation
- [ ] **Message-Driven**: All state changes via Bubble Tea messages

## Integration Quality
- [ ] **Mode Switching**: Seamless TUI/daemon operation
- [ ] **Shared Services**: Clean separation with shared business logic
- [ ] **Configuration**: Live config updates between TUI and daemon
- [ ] **Error Handling**: Comprehensive error handling with user feedback

## Maintainability
- [ ] **Extensible**: New features easy to add
- [ ] **Debuggable**: Clear execution paths
- [ ] **Documented**: Architecture matches implementation
- [ ] **Performant**: Fast UI updates, efficient daemon operation

---

This architecture provides a solid foundation that follows official Bubble Tea patterns while maintaining clean separation between the configuration TUI and hardware daemon service.