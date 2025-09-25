# Stream Controller X - Linux Configuration Tool

A Terminal UI (TUI) configuration application for the Razer Stream Controller X on Linux, built with clean architecture and domain-driven design.

## Features

✅ **Interactive TUI Configuration** - Easy-to-use terminal interface for button setup
✅ **11,604+ Nerd Font Icons** - Visual icon browser with searchable glyph library
✅ **Page-Based Layout System** - Organize buttons into multiple pages
✅ **App-Specific Configurations** - Context-aware buttons for different applications
✅ **Clean Architecture** - Domain-driven design with 4-layer architecture
✅ **Configuration Migration** - Automatic migration from old razer-stream-deck configs
✅ **Hardware Integration** - Real-time button press detection and display updates  

## Hardware Details

- **Device**: Razer Stream Controller X (USB ID: 1532:0d09)
- **Buttons**: 15 physical buttons in 5×3 grid
- **Displays**: 96×96 pixel LCD screen per button
- **Protocol**: WebSocket over USB Serial + HID for button input
- **Format**: RGB565 (16-bit) image format

## Quick Start

### Prerequisites

```bash
# Install required tools
sudo pacman -S go git

# Add user to required groups (for device access)
sudo usermod -a -G dialout,input $USER
# Log out and back in for group changes
```

### Installation & Usage

```bash
# Clone repository
git clone https://github.com/bryan/stream-controller-x
cd stream-controller-x

# Build the application
go build ./cmd/stream-controller-x

# Launch TUI configuration interface
sudo ./stream-controller-x --ui

# Run as background daemon
sudo ./stream-controller-x --daemon

# Interactive mode (default)
sudo ./stream-controller-x
```

### Operating Modes

- **TUI Mode** (`--ui`): Interactive configuration interface
- **Daemon Mode** (`--daemon`): Background service for hardware control
- **Interactive Mode**: Combined daemon + configuration access

## TUI Configuration Interface

### Button Configuration
Configure buttons through the visual TUI interface:

1. **Launch Configuration**: `sudo ./stream-controller-x --ui`
2. **Navigate Pages/Apps**: Use Tab to cycle through sidebar options
3. **Select Page/App**: Press Enter to view button grid
4. **Edit Button**: Navigate to button with arrow keys, press Enter
5. **Configure Button**: Fill out form with type, label, icon, and actions

### Button Types Supported
- **Command**: Execute shell commands or applications
- **URL**: Open websites in default browser
- **Keyboard**: Send keyboard shortcuts and key combinations
- **Folder**: Open file manager to specific directories
- **Clock**: Display current time with customizable format
- **Page Navigation**: Switch between different button page layouts

### Icon Selection
Browse and search through 11,604+ Nerd Font icons:
- Visual grid interface with real icon previews
- Search by name or category
- Instant preview in button configuration

## Configuration Management

### Automatic Migration
Seamlessly migrates existing configurations from the original `razer-stream-deck` project:
- Detects old config location: `~/.config/razer-stream-deck/config.yaml`
- Automatically copies to new location: `~/.config/stream-controller-x/config.yaml`
- Preserves all button configurations, pages, and app-specific settings
- Maintains backward compatibility with existing setups

### Configuration Structure
```yaml
pages:
  - name: "Main Page"
    description: "Primary button layout"
    buttons:
      - type: "command"
        label: "Terminal"
        icon: "nf-dev-terminal"
        command: "gnome-terminal"

apps:
  - name: "Visual Studio Code"
    executable: "code"
    buttons:
      - type: "keyboard"
        label: "Save All"
        keys: ["ctrl", "shift", "s"]
```

## Clean Architecture

Built with 4-layer clean architecture following domain-driven design:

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

### Key Components
- **Domain Layer**: Pure business logic with no dependencies
- **Application Layer**: Use cases and command coordination
- **Infrastructure Layer**: File I/O, device communication, external services
- **TUI Presentation Layer**: Bubble Tea interface following official patterns
- **Event-Driven**: Unified event bus replaces callback patterns
- **Command Pattern**: All business actions as executable commands

## Button Layout

```
[0]  [1]  [2]  [3]  [4]
[5]  [6]  [7]  [8]  [9]
[10] [11] [12] [13] [14]
```

## Protocol Details

### Display Communication
- **Interface**: USB CDC Serial (/dev/ttyACM0)
- **Baud Rate**: 256000
- **Protocol**: WebSocket frames over serial
- **Format**: RGB565 little-endian (2 bytes per pixel)
- **Resolution**: 96×96 pixels per button

### Button Input  
- **Interface**: USB HID (Interface 6)
- **Format**: 3-byte messages `[0x02, ButtonID, State]`
- **State**: 0x01 = pressed, 0x00 = released

### Button ID Mapping
```go
var buttonIDs = map[byte]int{
    0x1b: 0,   0x1c: 1,   0x1d: 2,   0x1e: 3,   0x1f: 4,
    0x20: 5,   0x21: 6,   0x22: 7,   0x23: 8,   0x24: 9,
    0x25: 10,  0x26: 11,  0x27: 12,  0x28: 13,  0x29: 14,
}
```

## Troubleshooting

### Device Not Found
```bash
# Check if device is connected
lsusb | grep 1532

# Check permissions (user should be in dialout and input groups)
ls -la /dev/ttyACM0 /dev/hidraw*
groups $USER
```

### TUI Interface Issues
```bash
# If TUI doesn't display properly
sudo ./stream-controller-x --ui

# Check terminal size (minimum 80x24 recommended)
tput cols; tput lines

# Test without hardware connection
./stream-controller-x --ui --no-device
```

### Configuration Issues
```bash
# Reset to default configuration
rm ~/.config/stream-controller-x/config.yaml
sudo ./stream-controller-x --ui

# Check configuration file location
ls -la ~/.config/stream-controller-x/
```

## Contributing

This project provides TUI configuration for the Razer Stream Controller X. Contributions welcome for:

- **TUI Enhancements**: New button types, improved forms, better navigation
- **Icon System**: Additional icon sources, better search functionality
- **Configuration**: Export/import features, template system, backup utilities
- **Application Integration**: Better app detection, more automation features
- **Architecture**: Clean architecture improvements, testing enhancements
- **Device Support**: Additional Razer devices, improved hardware integration
- **Cross-platform**: Windows and macOS support

## License

MIT License - See LICENSE file

## Acknowledgments

- Based on protocol analysis of [foxxyz/loupedeck](https://github.com/foxxyz/loupedeck)
- Inspired by [OpenRazer](https://github.com/openrazer/openrazer) reverse engineering work