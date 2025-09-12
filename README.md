# Stream Controller X - Linux Driver

An open-source Go driver for the Razer Stream Controller X (Loupedeck Live) on Linux.

## Features

✅ **Full Device Support** - Complete control over Razer Stream Controller X  
✅ **Button Detection** - Real-time monitoring of all 15 button press/release events  
✅ **Display Control** - Draw images and colors to each individual button screen  
✅ **Clean SDK** - Well-structured Go packages for easy integration  
✅ **Example Apps** - Demo applications showing all functionality  

## Hardware Details

- **Device**: Razer Stream Controller X (USB ID: 1532:0d09)
- **Buttons**: 15 physical buttons in 5×3 grid
- **Displays**: 96×96 pixel LCD screen per button
- **Protocol**: WebSocket over USB Serial + HID for button input
- **Format**: RGB565 (16-bit) image format

## Quick Start

### Prerequisites

```bash
# Install USB utilities
sudo pacman -S usbutils

# Add user to required groups
sudo usermod -a -G dialout,input $USER
# Log out and back in for group changes
```

### Installation

```bash
git clone https://github.com/bryan/stream-controller-x
cd stream-controller-x
go mod tidy
```

### Examples

```bash
# Test display functionality  
sudo go run cmd/test-display/main.go

# Interactive color demo with button presses
sudo go run examples/color_demo.go

# Discover button mapping
sudo go run cmd/button-discover/main.go

# Reset device if stuck
sudo go run cmd/reset/main.go
```

## SDK Usage

```go
package main

import (
    "image/color"
    "github.com/bryan/stream-controller-x/pkg/device"
)

func main() {
    // Create controller
    controller, err := device.New()
    if err != nil {
        panic(err)
    }
    defer controller.Close()

    // Handle button presses
    controller.OnButtonPress(func(button int, pressed bool) {
        if pressed {
            controller.Display().DrawButtonColor(button, color.White)
        } else {
            controller.Display().DrawButtonColor(button, color.Red)
        }
    })

    // Draw initial colors
    for i := 0; i < 15; i++ {
        controller.Display().DrawButtonColor(i, color.RGBA{255, 0, 0, 255})
    }

    select{} // Keep running
}
```

## Architecture

- **`pkg/device/`** - Main controller interface combining display and input  
- **`pkg/display/`** - Display management and image rendering
- **`pkg/input/`** - HID input handling for button presses
- **`examples/`** - Demo applications
- **`cmd/`** - Utility tools (reset, test, discovery)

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

# Check permissions
ls -la /dev/ttyACM0 /dev/hidraw*
```

### Connection Issues
```bash
# Reset device
sudo go run cmd/reset/main.go

# Test basic connectivity
sudo go run cmd/test-display/main.go
```

## Contributing

This project reverse engineers the Razer Stream Controller X USB protocol. Contributions welcome for:

- Additional device models
- Image processing utilities  
- Plugin system development
- Cross-platform support

## License

MIT License - See LICENSE file

## Acknowledgments

- Based on protocol analysis of [foxxyz/loupedeck](https://github.com/foxxyz/loupedeck)
- Inspired by [OpenRazer](https://github.com/openrazer/openrazer) reverse engineering work