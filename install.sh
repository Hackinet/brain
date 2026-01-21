#!/bin/bash
set -e

# brain CLI installer
# Usage: curl -fsSL https://raw.githubusercontent.com/Hackinet/brain/main/install.sh | bash

VERSION="0.1.0"
REPO="Hackinet/brain"
INSTALL_DIR="${HOME}/.local/bin"
BINARY_NAME="brain"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
    x86_64) ARCH="amd64" ;;
    aarch64|arm64) ARCH="arm64" ;;
    *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
    darwin|linux) ;;
    *) echo "Unsupported OS: $OS"; exit 1 ;;
esac

DOWNLOAD_URL="https://github.com/${REPO}/releases/download/v${VERSION}/brain-${OS}-${ARCH}"

echo "Installing brain ${VERSION} for ${OS}/${ARCH}..."

# Create install directory
mkdir -p "${INSTALL_DIR}"

# Download binary
curl -fsSL "${DOWNLOAD_URL}" -o "${INSTALL_DIR}/${BINARY_NAME}"

# Make executable
chmod +x "${INSTALL_DIR}/${BINARY_NAME}"

# Check if in PATH
if [[ ":$PATH:" != *":${INSTALL_DIR}:"* ]]; then
    echo ""
    echo "Add this to your shell config (~/.bashrc, ~/.zshrc, etc.):"
    echo ""
    echo "    export PATH=\"\$HOME/.local/bin:\$PATH\""
    echo ""
fi

echo ""
echo "Installed brain to ${INSTALL_DIR}/${BINARY_NAME}"
echo ""
echo "Run 'brain help' to get started."
echo ""
echo "For Claude Code plugin support, run:"
echo "    /plugin marketplace add ${REPO}"
echo "    /plugin install brain@brain --scope user"
