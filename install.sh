#!/bin/bash
set -e

# brain CLI installer
# Usage: curl -fsSL https://raw.githubusercontent.com/Hackinet/brain/main/install.sh | bash

VERSION="0.1.0"
REPO="Hackinet/brain"
INSTALL_DIR="${HOME}/.local/bin"
BINARY_NAME="brain"
PLUGIN_DIR="${HOME}/.claude/plugins/brain"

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

echo "Installed binary to ${INSTALL_DIR}/${BINARY_NAME}"

# Install Claude plugin
echo "Installing Claude plugin..."

mkdir -p "${PLUGIN_DIR}/.claude-plugin"
mkdir -p "${PLUGIN_DIR}/skills/init"
mkdir -p "${PLUGIN_DIR}/skills/list"
mkdir -p "${PLUGIN_DIR}/skills/create"
mkdir -p "${PLUGIN_DIR}/skills/show"
mkdir -p "${PLUGIN_DIR}/skills/edit"
mkdir -p "${PLUGIN_DIR}/skills/delete"

# Plugin manifest
cat > "${PLUGIN_DIR}/.claude-plugin/plugin.json" << 'PLUGIN_EOF'
{
  "name": "brain",
  "description": "Graph nodes and relations CLI for knowledge management",
  "version": "0.1.0"
}
PLUGIN_EOF

# Skills
cat > "${PLUGIN_DIR}/skills/init/SKILL.md" << 'SKILL_EOF'
---
name: init
description: Initialize brain in the current project
---

Initialize the brain graph storage in the current project.

Run: `brain init`
SKILL_EOF

cat > "${PLUGIN_DIR}/skills/list/SKILL.md" << 'SKILL_EOF'
---
name: list
description: List all brain nodes and relations
---

List all nodes and relations in the brain graph.

If the user wants to see nodes, run: `brain node list`
If the user wants to see relations, run: `brain relation list`
If unspecified, show both.

$ARGUMENTS
SKILL_EOF

cat > "${PLUGIN_DIR}/skills/create/SKILL.md" << 'SKILL_EOF'
---
name: create
description: Create a new brain node or relation
---

Create a new node or relation in the brain graph.

For nodes: `brain node create "<text>"`
For relations: `brain relation create <source_id> <target_id> -t "<label>"`

$ARGUMENTS
SKILL_EOF

cat > "${PLUGIN_DIR}/skills/show/SKILL.md" << 'SKILL_EOF'
---
name: show
description: Show details of a brain node or relation
---

Show details of a specific node or relation.

For nodes: `brain node show <id>`
For relations: `brain relation show <id>`

Partial IDs are supported.

$ARGUMENTS
SKILL_EOF

cat > "${PLUGIN_DIR}/skills/edit/SKILL.md" << 'SKILL_EOF'
---
name: edit
description: Edit a brain node or relation text
---

Edit the text of an existing node or relation (overwrites).

For nodes: `brain node edit <id> "<new text>"`
For relations: `brain relation edit <id> "<new text>"`

Partial IDs are supported.

$ARGUMENTS
SKILL_EOF

cat > "${PLUGIN_DIR}/skills/delete/SKILL.md" << 'SKILL_EOF'
---
name: delete
description: Delete a brain node or relation
---

Delete a node or relation from the brain graph.

For nodes: `brain node delete <id>` (also removes related relations)
For relations: `brain relation delete <id>`

Partial IDs are supported.

$ARGUMENTS
SKILL_EOF

echo "Installed Claude plugin to ${PLUGIN_DIR}"

# Check if in PATH
if [[ ":$PATH:" != *":${INSTALL_DIR}:"* ]]; then
    echo ""
    echo "Add this to your shell config (~/.bashrc, ~/.zshrc, etc.):"
    echo ""
    echo "    export PATH=\"\$HOME/.local/bin:\$PATH\""
    echo ""
fi

echo ""
echo "Done! Run 'brain help' to get started."
echo "Use /brain:list, /brain:create, etc. in Claude Code."
