# Stream Controller X - Implementation Plan

## ✅ COMPLETED: Clean Architecture Implementation

**Status**: This document reflects the original implementation plan. **All major architectural issues have been resolved** through clean architecture implementation.

## What Was Actually Implemented

Instead of the incremental fixes originally planned, we implemented a complete clean architecture solution:

### ✅ **Major Accomplishments**
1. **Clean Architecture Implementation**: Full 4-layer architecture (Domain → Application → Infrastructure → Presentation)
2. **Eliminated Callback Hell**: Event-driven architecture with unified `primitives.EventBus`
3. **Domain-Driven Design**: Business logic properly isolated in domain services
4. **Configuration Migration**: Built into domain services with proper event handling
5. **Unified Event System**: Single event bus replaces scattered callback patterns

### ✅ **Architecture Overview**
```
internal/
├── domain/primitives/         # Core domain events, errors, interfaces
├── domain/config/            # Configuration business logic
├── domain/device/            # Device business logic
├── application/commands/     # Command pattern implementation
├── application/config/       # High-level configuration services
├── infrastructure/config/    # File-based persistence + icon services
├── infrastructure/device/    # Hardware communication
└── tui/                     # Clean presentation layer
    ├── services.go          # Clean architecture integration
    ├── clean_orchestrator.go # Event-driven orchestration
    └── clean_action_handler.go # Domain-driven actions
```

---

## Original Implementation Plan (Reference)

**Note**: The following was the original analysis and plan, kept for reference. Most issues identified have been resolved through the clean architecture implementation above.

## Current Status Assessment

### ✅ What Works Well
- Navigation system (Tab/Enter cycles)
- Component architecture and focus management
- UI rendering and layout
- Configuration parsing and default generation
- Page/App list display

### ❌ Critical Blockers
1. **Button editing completely non-functional** (placeholder implementation)
2. **Configuration migration gap** (old configs ignored)
3. **App button data model mismatch** (virtual pages don't persist)
4. **Silent error handling** (failures invisible to user)
5. **Missing form integration** (11,604 icons inaccessible)

### 📊 Completion Estimate
- **UI/Navigation**: 85% complete
- **Core Business Logic**: 15% complete
- **Integration**: 10% complete
- **Error Handling**: 5% complete

---

# PHASE 1: CRITICAL FOUNDATIONS 🚨

## 1.1 Configuration Migration Strategy
**Priority: CRITICAL** | **Effort: 2-4 hours** | **Risk: Low**

### Problem
Users lose existing configuration when upgrading from razer-stream-deck.

### Implementation
```go
// In config/config.go - modify LoadConfig()
func LoadConfig(path string) (*Config, error) {
    // Try new location first
    if data, err := os.ReadFile(path); err == nil {
        return parseConfig(data)
    }

    // Fallback to old location if new doesn't exist
    oldPath := getOldConfigPath()
    if data, err := os.ReadFile(oldPath); err == nil {
        config := parseConfig(data)
        // Migrate to new location
        if err := SaveConfig(config, path); err == nil {
            log.Printf("Migrated config from %s to %s", oldPath, path)
        }
        return config
    }

    // Generate default if neither exists
    return createDefaultAndSave(path)
}

func getOldConfigPath() string {
    home, _ := os.UserHomeDir()
    return filepath.Join(home, ".config", "razer-stream-deck", "config.yaml")
}
```

### Testing
- [ ] Test with existing old config
- [ ] Test with no config (default generation)
- [ ] Test migration logging
- [ ] Verify daemon still works after migration

---

## 1.2 Button Form Implementation
**Priority: CRITICAL** | **Effort: 8-16 hours** | **Risk: Medium**

### Problem
Button editing shows "Coming Soon" placeholder. Core functionality missing.

### Current State Analysis
```go
// button_form_wrapper.go - PLACEHOLDER
func (w *ButtonFormWrapper) StartEdit(buttonIndex int, buttonConfig *config.ButtonConfig, onSubmit func(int, map[string]string)) {
    w.active = true  // That's all it does!
}

func (w *ButtonFormWrapper) View(width, height int) string {
    return "Button Form\n(Coming Soon)"  // Not functional
}
```

### Implementation Strategy

#### Option A: Implement Full Form (Recommended)
Build complete button editing form with all fields:

```go
type ButtonFormState struct {
    buttonIndex    int
    originalConfig *config.ButtonConfig
    onSubmit      func(int, map[string]string)

    // Form fields
    typeField     textinput.Model
    labelField    textinput.Model
    iconField     textinput.Model
    commandField  textinput.Model
    // ... other fields

    currentField  int
    errors        map[string]string
}

func (f *ButtonForm) StartEdit(buttonIndex int, config *config.ButtonConfig, onSubmit func(int, map[string]string)) {
    f.buttonIndex = buttonIndex
    f.originalConfig = config
    f.onSubmit = onSubmit

    // Pre-populate fields from existing config
    if config != nil {
        f.typeField.SetValue(config.Type)
        f.labelField.SetValue(config.Label)
        // ... populate all fields
    }
}
```

#### Option B: Progressive Implementation
1. **Phase 1**: Basic form (type, label, command)
2. **Phase 2**: Add icon selection integration
3. **Phase 3**: Add advanced fields (colors, args)

### Form Architecture
```
ButtonForm (container)
├── TypeSelector (dropdown)
├── BasicFields (label, icon, etc.)
├── ConditionalFields (based on type)
│   ├── CommandFields (command, args)
│   ├── KeyboardFields (keys)
│   ├── URLFields (url)
│   └── PageNavFields (action, target)
├── ColorPickers (bg_color, text_color)
└── ActionButtons (save, cancel)
```

### Integration Points
- **Icon Browser**: Hook into existing 11,604 icon system
- **App Selector**: For command-type buttons
- **Validation**: Real-time field validation
- **Preview**: Show button appearance as configured

### Testing Requirements
- [ ] Form displays with existing config
- [ ] Form displays empty for new buttons
- [ ] All button types work correctly
- [ ] Form validation prevents invalid configs
- [ ] Save/cancel flows work
- [ ] Icon browser integration
- [ ] Color picker functionality

---

## 1.3 App Button Data Model Fix
**Priority: HIGH** | **Effort: 4-6 hours** | **Risk: Medium**

### Problem
App button editing creates "virtual pages" that don't map back to AppConfig.Buttons structure.

### Current Broken Flow
```go
// Creates virtual page from app
appPage := &config.PageLayout{
    Name: selectedApp.Name,
    Buttons: selectedApp.Buttons,  // Reference to app buttons
}

// User edits virtual page
// Changes get saved to... where? Virtual page has no persistence
```

### Solution: App-Aware Edit Context
```go
type EditContext struct {
    Type        string  // "page" or "app"
    PageIndex   int     // For pages
    AppIndex    int     // For apps
    ButtonIndex int     // Button being edited
}

func (h *UserActionHandler) handleAppSelection() tea.Cmd {
    // Don't create virtual page, track app context
    h.currentEditContext = EditContext{
        Type: "app",
        AppIndex: selectedIndex,
    }

    // Display app buttons in grid
    h.setCurrentPageFunc(createAppDisplayPage(selectedApp))
}

func (h *UserActionHandler) updateButtonInConfig(buttonIndex int, buttonConfig *config.ButtonConfig) error {
    switch h.currentEditContext.Type {
    case "page":
        // Save to Pages[pageIndex].Buttons[buttonIndex]
        h.config.Pages[h.currentEditContext.PageIndex].Buttons[buttonIndex] = *buttonConfig
    case "app":
        // Save to Apps[appIndex].Buttons[buttonIndex]
        h.config.Apps[h.currentEditContext.AppIndex].Buttons[buttonIndex] = *buttonConfig
    }
}
```

### Testing
- [ ] Edit app button, verify saves to Apps section
- [ ] Edit page button, verify saves to Pages section
- [ ] Switch between page/app editing
- [ ] Verify config file structure after mixed edits

---

# PHASE 2: USER EXPERIENCE IMPROVEMENTS 🔧

## 2.1 Error Handling & User Feedback
**Priority: HIGH** | **Effort: 3-5 hours** | **Risk: Low**

### Problem
Silent failures - users don't know when saves fail or operations go wrong.

### Implementation
```go
type StatusMessage struct {
    Type    string  // "success", "error", "warning"
    Message string
    Timeout time.Duration
}

// Add to orchestrator
type Orchestrator struct {
    // ... existing fields
    statusMessage *StatusMessage
    statusTimer   *time.Timer
}

// Show feedback
func (o *Orchestrator) ShowStatus(msgType, message string) {
    o.statusMessage = &StatusMessage{
        Type: msgType,
        Message: message,
        Timeout: 3 * time.Second,
    }
    // Start timer to clear message
}

// In user_action_handler.go
func (h *UserActionHandler) saveConfigToDisk() error {
    if err := config.SaveConfig(h.config, configPath); err != nil {
        h.showError("Failed to save configuration: " + err.Error())
        return err
    }
    h.showSuccess("Configuration saved successfully")
    return nil
}
```

### Status Display Integration
- Add status bar to UI header
- Color-coded messages (green=success, red=error, yellow=warning)
- Auto-dismiss after timeout
- User can press Escape to dismiss manually

---

## 2.2 Icon Browser Integration
**Priority: MEDIUM** | **Effort: 4-6 hours** | **Risk: Low**

### Current State
Icon browser exists but isn't connected to button form.

### Integration Plan
```go
// In button form - add icon selection
func (f *ButtonForm) handleIconBrowse() {
    f.focusManager.FocusIconBrowser()
    // Set callback for icon selection
    iconBrowser := f.components.GetIconBrowser()
    iconBrowser.SetSelectionCallback(f.onIconSelected)
}

func (f *ButtonForm) onIconSelected(iconName string) {
    f.iconField.SetValue(iconName)
    f.focusManager.ExitOverlay() // Return to form
}
```

### UX Flow
1. User editing button form
2. Press 'I' or Enter on icon field
3. Icon browser opens as overlay
4. User selects icon (visual grid)
5. Browser closes, form updated
6. User continues editing

---

## 2.3 Form Validation & Preview
**Priority: MEDIUM** | **Effort: 6-8 hours** | **Risk: Medium**

### Real-time Validation
- Required fields highlighted
- Invalid values marked in red
- Command existence checking
- Icon name validation against available icons

### Button Preview
- Live preview of button appearance
- Shows icon + label + colors
- Updates as user types
- Helps validate visual appearance

---

# PHASE 3: TESTING & POLISH 🧪

## 3.1 Integration Testing
**Priority: HIGH** | **Effort: 4-6 hours** | **Risk: Low**

### End-to-End Test Scenarios
1. **Fresh Install**: No config → default generation → edit buttons → save
2. **Migration**: Old config → automatic migration → verify data integrity
3. **Page Editing**: Select page → edit buttons → verify persistence
4. **App Editing**: Select app → edit buttons → verify Apps section updated
5. **Error Recovery**: Simulate save failures → verify user feedback
6. **Form Workflow**: Edit all button types → verify all fields work

### Automated Testing Strategy
```bash
# Test script structure
tests/
├── integration/
│   ├── config_migration_test.sh
│   ├── button_editing_test.sh
│   └── error_handling_test.sh
├── fixtures/
│   ├── old_config.yaml
│   └── expected_migrated.yaml
└── run_all_tests.sh
```

---

## 3.2 Performance & Polish
**Priority: LOW** | **Effort: 2-4 hours** | **Risk: Low**

- Optimize icon browser loading (lazy load)
- Add keyboard shortcuts reference
- Improve form navigation (Tab between fields)
- Add confirmation dialogs for destructive actions

---

# IMPLEMENTATION TIMELINE

## Week 1: Core Functionality
- **Day 1-2**: Configuration migration (#1.1)
- **Day 3-5**: Button form implementation (#1.2)

## Week 2: Data Model & Integration
- **Day 1-2**: App button data model fix (#1.3)
- **Day 3-4**: Error handling & feedback (#2.1)
- **Day 5**: Icon browser integration (#2.2)

## Week 3: Testing & Polish
- **Day 1-3**: Integration testing (#3.1)
- **Day 4-5**: Form validation & preview (#2.3)

## Week 4: Final QA & Documentation
- **Day 1-2**: End-to-end testing
- **Day 3-4**: Documentation updates
- **Day 5**: Release preparation

---

# SUCCESS CRITERIA

## Functional Requirements
- [ ] Users can edit all button types through form
- [ ] App and page buttons save to correct config sections
- [ ] Old configurations migrate automatically
- [ ] Users receive feedback on save success/failure
- [ ] Icon browser accessible from button form

## Quality Requirements
- [ ] No silent failures - all errors shown to user
- [ ] Form validation prevents invalid configurations
- [ ] End-to-end testing covers all user journeys
- [ ] Configuration file structure maintains compatibility

## User Experience
- [ ] Form is intuitive and responsive
- [ ] Icon selection is visual and efficient
- [ ] Error messages are helpful and actionable
- [ ] Migration happens transparently

---

# RISK MITIGATION

## High Risk Items
1. **Button Form Complexity**: Start with minimal viable form, iterate
2. **Data Model Changes**: Maintain backward compatibility
3. **Integration Testing**: Test on clean systems

## Contingency Plans
- If full form is too complex, implement basic form first
- If migration fails, provide manual migration tool
- If testing reveals major issues, phase releases

---

This plan transforms the TUI from a impressive-looking prototype into a fully functional configuration tool. The phased approach ensures we tackle critical issues first while building toward a polished user experience.