#!/bin/bash
set -e

echo "🚀 Razer Stream Controller Installation"
echo "====================================="

# Check if running as root
if [ "$EUID" -eq 0 ]; then
    echo "❌ Do not run this installer as root"
    echo "   The installer will prompt for sudo when needed"
    exit 1
fi

# Check dependencies
echo "📋 Checking dependencies..."
command -v go >/dev/null 2>&1 || { echo "❌ Go is required but not installed"; exit 1; }
command -v xdotool >/dev/null 2>&1 || { echo "❌ xdotool is required but not installed"; exit 1; }

echo "✅ Dependencies satisfied"

# Build the application
echo "🔨 Building application..."
go build -o razer-stream-deck ./cmd/razer-stream-deck/

# Install udev rules
echo "🔧 Installing udev rules..."
sudo cp scripts/99-razer-stream-controller.rules /etc/udev/rules.d/
sudo udevadm control --reload-rules
sudo udevadm trigger

# Add user to plugdev group if not already
if ! groups | grep -q plugdev; then
    echo "👥 Adding user to plugdev group..."
    sudo usermod -a -G plugdev $USER
    echo "⚠️  You need to log out and back in for group changes to take effect"
fi

# Install binary (optional)
read -p "📦 Install binary to /usr/local/bin? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    sudo cp razer-stream-deck /usr/local/bin/
    echo "✅ Binary installed to /usr/local/bin/razer-stream-deck"
fi

echo ""
echo "🎉 Installation complete!"
echo ""
echo "Usage:"
echo "  ./razer-stream-deck           # Interactive mode"
echo "  ./razer-stream-deck --daemon  # Background daemon"
echo "  ./razer-stream-deck --ui      # Configuration interface"
echo "  ./razer-stream-deck --version # Show version"
echo ""
echo "Examples are available in the examples/ directory"