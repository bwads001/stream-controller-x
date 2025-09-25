# Razer Stream Deck Linux Driver Development Guide

This document contains development guidelines, architecture patterns, and code standards for the Razer Stream Deck Linux driver project.

## Project Overview

This is a Linux driver and TUI application for the Razer Stream Deck, providing:
- Device communication and control
- Terminal-based configuration interface (TUI)
- Button configuration with rich visual selection
- Icon management with 11,604+ Nerd Font glyphs
- Application detection and integration
- Page-based layout system

## Project Structure

```
stream-controller-x/
├── cmd/                   # Command-line executables
├── internal/              # Private application code
│   ├── tui/              # Terminal User Interface (bubbletea)
│   ├── daemon/           # Background service
│   └── appdetect/        # Application detection
├── pkg/                  # Public library code
│   ├── config/           # Configuration structures
│   └── display/          # Display utilities and glyph discovery
├── docs/                 # Documentation
├── examples/             # Usage examples
└── assets/              # Static assets (fonts, icons)
```

## Code Standards

### Go Style Guidelines
- Follow standard Go conventions (gofmt, golint)
- Use meaningful variable and function names
- Write godoc comments for public functions
- Handle errors explicitly - never ignore them
- Use structured logging with context

### AI-Friendly File Organization Rules
- **AI-Friendly File Sizes**: Prefer 200-350 lines per file. Maximum 500 lines only when functionality is tightly cohesive
- **Single responsibility** - each file should have one clear purpose
- **No mixed concerns** - never combine different responsibilities in one file
- **Logical grouping** - related functionality stays together within reasonable file sizes
- **Clear naming** - file names reflect their purpose
- **AI Navigation Helpers** - Use clear section comments (// ===== SECTION NAME =====) for AI navigation within larger files

### CURRENT CLEAN ARCHITECTURE (IMPLEMENTED)
```
# Domain Layer - Core business logic
internal/domain/
├── primitives/          # Core domain building blocks
│   ├── errors.go       # Domain errors and validation
│   ├── events.go       # Business events (ButtonConfigured, PageCreated, etc.)
│   └── event_bus.go    # Event bus interface
├── config/
│   └── service.go      # Configuration business logic
└── device/
    └── service.go      # Device business logic

# Application Layer - Use cases and coordination
internal/application/
├── commands/
│   └── command.go      # Command pattern implementation
├── config/
│   └── service.go      # High-level configuration operations
└── device/
    └── service.go      # High-level device operations

# Infrastructure Layer - External systems
internal/infrastructure/
├── config/
│   ├── repository.go   # File-based config persistence
│   └── icon_service.go # Nerd Font icon integration
└── device/
    └── repository.go   # Hardware device communication

# Presentation Layer - TUI interface
internal/tui/
├── services.go              # Clean architecture integration layer
├── clean_orchestrator.go    # Domain-driven orchestration
├── clean_action_handler.go  # Domain-driven action processing
├── app.go                   # Entry point using clean architecture
├── component_registry.go    # Component lifecycle management
├── focus_manager.go         # Focus state transitions
├── view_renderer.go         # View rendering system
├── button_grid.go           # 3x5 button grid display
├── button_details.go        # Button details view
├── icon_browser_*.go        # 11,604 icon browser system
└── [form components]        # Form implementation components
```

**Clean Architecture Principles:**
- **Domain-Driven Design**: Business logic isolated in domain layer
- **Event-Driven Architecture**: Unified event bus replaces callback hell
- **Command Pattern**: All business actions as executable commands
- **Repository Pattern**: Clean data access abstraction
- **Dependency Inversion**: All layers depend on interfaces, not implementations
- **Single Responsibility**: Each service has one clear business purpose

## Critical Button Form System

The button form is the core feature of this application. It MUST implement:

### Specification Requirements
- **Rich Visual Selection Lists** - NOT basic dropdowns, but visual interfaces showing actual content
- **Progressive Disclosure** - Only relevant fields shown based on button type  
- **All 6 Button Types**: command, url, keyboard, folder, clock, page_nav
- **Icon Integration** - 11,604 Nerd Font icons with visual browser
- **App Integration** - Automatic application detection and selection

### Button Form Architecture (3 Files)
1. **button_form_types.go** (200 lines) - All types, constants, validation errors
2. **button_form.go** (635 lines) - Complete form implementation with clear sections
3. **button_form_integration.go** (280 lines) - ComponentRegistry wrapper for backward compatibility

## System Commands and Permissions

### Sudo Commands
- NEVER attempt to run sudo commands directly
- When sudo is required, ask the user to run the command instead
- Provide the exact command for the user to execute

### General Behaviors
- Be curious
- Verify verify verify - use actions to double check information from local files and web resources.
- Should, could, might, maybe, probably, possibly: These are trigger words signaling the need to ask a question or finding reference in files or docs.

### Documentation is key! 
- ~/Documents/ is a treasure trove. Always check here first.
- Context7 MCP can be used to help generate new docs.
- Playwright can be used if web search is not giving the results. Some websites aren't designed for llm consumption and need the visual interface playwright provides.
- Be proactive! Suggest creating new docs to the user. "We don't have documentation for this. Would you like me to help create a doc file?".

---

## ✅ CLEAN ARCHITECTURE SUCCESSFULLY IMPLEMENTED

**Status**: The modular-first development policy below has been successfully implemented through clean architecture.

**Current State**:
- ✅ **4-Layer Clean Architecture** implemented (Domain → Application → Infrastructure → Presentation)
- ✅ **Event-Driven System** replaces callback hell
- ✅ **Domain Services** handle all business logic
- ✅ **Repository Pattern** abstracts data access
- ✅ **Command Pattern** for all business actions
- ✅ **Single Responsibility** - each component has clear purpose

**Files Following Clean Architecture**:
- `internal/domain/primitives/` - Core domain building blocks
- `internal/application/config/service.go` - High-level configuration operations
- `internal/infrastructure/config/repository.go` - File-based persistence
- `internal/tui/services.go` - Clean architecture integration
- `internal/tui/clean_orchestrator.go` - Event-driven orchestration
- `internal/tui/clean_action_handler.go` - Domain-driven action processing

**Next Steps**: Focus on completing button form implementation and testing the integrated system.

---

## CRITICAL: MODULAR-FIRST DEVELOPMENT POLICY

### **STOP AND DELETE RULE**
When encountering ANY file that violates our architecture principles:

1. **IMMEDIATELY STOP** editing the file
2. **RECOGNIZE** the violation: "WAIT - we should not edit this file. We should delete it and do this correctly."
3. **DELETE** the offending file
4. **REDESIGN** with proper modular architecture from the ground up

### **NEVER ADD TO FILES THAT MIX CONCERNS**
- **NEVER** continue adding functionality to files that mix concerns
- **NEVER** assume existing file structure is acceptable
- **ALWAYS** design modules FIRST, implementation SECOND
- **File size matters for AI** - keep within 200-500 line range for optimal AI comprehension
- **Separation of concerns is primary** - but logical cohesion within reasonable file sizes is preferred

### **DESIGN MODULES FIRST PRINCIPLE**
Before writing ANY code:
1. **IDENTIFY** all concerns and responsibilities
2. **SEPARATE** into logical modules with clear interfaces  
3. **VERIFY** each module has single responsibility
4. **CHECK** file size will be AI-friendly (200-500 lines)
5. **ONLY THEN** implement

### **NO SHORTCUTS POLICY**
- **NO temporary solutions** - everything must be production quality
- **NO quick fixes** - proper architecture required
- **NO mixed concerns** - strict separation enforced
- **NO large files** - AI-friendly sizes mandatory

---

# important-instruction-reminders
Do what has been asked; nothing more, nothing less.
NEVER create files unless they're absolutely necessary for achieving your goal.
ALWAYS prefer editing an existing file to creating a new one.
NEVER proactively create documentation files (*.md) or README files. Only create documentation files if explicitly requested by the User.