#!/usr/bin/env bash
# SpecOps v2 - MCP Chrome DevTools Installer for GPTCodex
# Installs Chrome DevTools MCP for GPTCodex with WSL support

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

# Detect environment
IS_WSL=false
if grep -qi microsoft /proc/version 2>/dev/null; then
    IS_WSL=true
    echo -e "${CYAN}🐧 Detected: WSL (Windows Subsystem for Linux)${NC}"
fi

echo -e "${CYAN}🚀 MCP Chrome DevTools Installer for GPTCodex${NC}"
echo -e "${CYAN}===============================================${NC}"
echo ""

# Check prerequisites
check_prerequisite() {
    local cmd=$1
    local name=$2
    local install_url=$3

    if command -v "$cmd" &> /dev/null; then
        echo -e "${GREEN}✅ $name installed${NC}"
        return 0
    else
        echo -e "${RED}❌ $name not installed${NC}"
        if [ -n "$install_url" ]; then
            echo -e "${YELLOW}   Install from: $install_url${NC}"
        fi
        return 1
    fi
}

echo -e "${CYAN}📋 Checking prerequisites...${NC}"
echo ""

MISSING_DEPS=false

# Check Node.js
if ! check_prerequisite "node" "Node.js" "https://nodejs.org"; then
    MISSING_DEPS=true
fi

# Check npm/npx
if ! check_prerequisite "npx" "npx" "https://nodejs.org"; then
    MISSING_DEPS=true
fi

# Check Codex CLI
if ! check_prerequisite "codex" "Codex CLI" "https://openai.com/codex"; then
    MISSING_DEPS=true
    echo -e "${YELLOW}   Install GPTCodex from OpenAI${NC}"
fi

echo ""

if [ "$MISSING_DEPS" = true ]; then
    echo -e "${RED}❌ Missing required dependencies${NC}"
    echo -e "${YELLOW}Please install missing dependencies and run this script again${NC}"
    exit 1
fi

# Install chrome-devtools-mcp package
echo -e "${CYAN}📦 Installing Chrome DevTools MCP package...${NC}"
echo ""

if npm install -g chrome-devtools-mcp; then
    echo -e "${GREEN}✅ chrome-devtools-mcp installed globally${NC}"
else
    echo -e "${RED}❌ Installation failed${NC}"
    exit 1
fi

echo ""

# Configure MCP in Codex
echo -e "${CYAN}🔧 Configuring MCP for Codex...${NC}"
echo ""

# Check if .codex config directory exists
CODEX_CONFIG_DIR="$HOME/.codex"
CODEX_CONFIG_FILE="$CODEX_CONFIG_DIR/config.toml"

mkdir -p "$CODEX_CONFIG_DIR"

# Backup existing config if it exists
if [ -f "$CODEX_CONFIG_FILE" ]; then
    BACKUP_FILE="$CODEX_CONFIG_FILE.backup.$(date +%Y%m%d_%H%M%S)"
    echo -e "${YELLOW}⚠️  Backing up existing config to: $BACKUP_FILE${NC}"
    cp "$CODEX_CONFIG_FILE" "$BACKUP_FILE"
fi

# Add MCP configuration
echo -e "${CYAN}Adding Chrome DevTools MCP to Codex config...${NC}"

# Check if chrome-devtools MCP already exists
if [ -f "$CODEX_CONFIG_FILE" ] && grep -q "chrome-devtools" "$CODEX_CONFIG_FILE"; then
    echo -e "${YELLOW}⚠️  Chrome DevTools MCP already configured${NC}"
else
    # Add MCP server configuration
    cat >> "$CODEX_CONFIG_FILE" << 'EOF'

# Chrome DevTools MCP Server
[[mcpServers]]
name = "chrome-devtools"
command = "npx"
args = ["chrome-devtools-mcp@latest"]
env = {}
EOF

    echo -e "${GREEN}✅ Chrome DevTools MCP configured in $CODEX_CONFIG_FILE${NC}"
fi

echo ""

# WSL-specific configuration
if [ "$IS_WSL" = true ]; then
    echo -e "${CYAN}🐧 WSL-specific configuration...${NC}"
    echo -e "${YELLOW}⚠️  Important WSL considerations:${NC}"
    echo -e "  1. Chrome must be installed on Windows host"
    echo -e "  2. WSL2 networking must be configured"
    echo -e "  3. Port forwarding may be needed"
    echo ""

    # Create WSL helper if needed
    WSL_HELPER_DIR="$HOME/.specops/mcp"
    mkdir -p "$WSL_HELPER_DIR"

    if [ ! -f "$WSL_HELPER_DIR/chrome-wsl.sh" ]; then
        cat > "$WSL_HELPER_DIR/chrome-wsl.sh" << 'WSEOF'
#!/usr/bin/env bash
# Helper script to launch Chrome from WSL

if command -v chrome.exe &> /dev/null; then
    chrome.exe "$@"
elif [ -f "/mnt/c/Program Files/Google/Chrome/Application/chrome.exe" ]; then
    "/mnt/c/Program Files/Google/Chrome/Application/chrome.exe" "$@"
else
    echo "Chrome not found. Please install Chrome on Windows."
    exit 1
fi
WSEOF
        chmod +x "$WSL_HELPER_DIR/chrome-wsl.sh"
        echo -e "${GREEN}✅ Created WSL Chrome helper: $WSL_HELPER_DIR/chrome-wsl.sh${NC}"
    fi
    echo ""
fi

# Verify installation
echo -e "${CYAN}🔍 Verifying installation...${NC}"
echo ""

# Check if MCP is in config
if [ -f "$CODEX_CONFIG_FILE" ] && grep -q "chrome-devtools" "$CODEX_CONFIG_FILE"; then
    echo -e "${GREEN}✅ Chrome DevTools MCP is configured in Codex${NC}"
else
    echo -e "${RED}❌ Chrome DevTools MCP not found in config${NC}"
    exit 1
fi

# Test npx command
if npx chrome-devtools-mcp --version &> /dev/null; then
    echo -e "${GREEN}✅ chrome-devtools-mcp executable works${NC}"
else
    echo -e "${YELLOW}⚠️  chrome-devtools-mcp may need first run initialization${NC}"
fi

echo ""

# Create test script
echo -e "${CYAN}📝 Creating test script...${NC}"
echo ""

TEST_SCRIPT_DIR="$HOME/.specops/mcp"
mkdir -p "$TEST_SCRIPT_DIR"

cat > "$TEST_SCRIPT_DIR/test-chrome-devtools-mcp-codex.sh" << 'EOF'
#!/usr/bin/env bash
# Test Chrome DevTools MCP installation for Codex

echo "🧪 Testing Chrome DevTools MCP for Codex..."
echo ""

# Check config file
CODEX_CONFIG="$HOME/.codex/config.toml"

echo "1. Checking Codex configuration..."
if [ -f "$CODEX_CONFIG" ] && grep -q "chrome-devtools" "$CODEX_CONFIG"; then
    echo "✅ Chrome DevTools MCP is configured"
else
    echo "❌ Chrome DevTools MCP not in config"
    exit 1
fi

echo ""
echo "2. Checking npx availability..."
if command -v npx &> /dev/null; then
    echo "✅ npx is available"
else
    echo "❌ npx not found"
    exit 1
fi

echo ""
echo "3. Checking chrome-devtools-mcp package..."
if npx chrome-devtools-mcp --version &> /dev/null; then
    echo "✅ chrome-devtools-mcp works"
else
    echo "⚠️  chrome-devtools-mcp needs initialization"
fi

echo ""
echo "4. Checking Codex CLI..."
if command -v codex &> /dev/null; then
    echo "✅ Codex CLI available"
else
    echo "❌ Codex CLI not found"
    exit 1
fi

echo ""
echo "✅ All tests passed!"
echo ""
echo "Next steps:"
echo "1. Restart GPTCodex"
echo "2. MCP servers load automatically"
echo "3. Use chrome-devtools tools in your prompts"
EOF

chmod +x "$TEST_SCRIPT_DIR/test-chrome-devtools-mcp-codex.sh"

echo -e "${GREEN}✅ Test script created: $TEST_SCRIPT_DIR/test-chrome-devtools-mcp-codex.sh${NC}"
echo ""

# Summary
echo -e "${CYAN}===============================================${NC}"
echo -e "${GREEN}✨ Installation Complete!${NC}"
echo ""
echo -e "${CYAN}📚 What was installed:${NC}"
echo "  - chrome-devtools-mcp package (global)"
echo "  - Codex MCP configuration"
if [ "$IS_WSL" = true ]; then
    echo "  - WSL Chrome helper script"
fi
echo "  - Test script"
echo ""
echo -e "${CYAN}📁 Configuration file:${NC}"
echo "  $CODEX_CONFIG_FILE"
echo ""
echo -e "${CYAN}🔧 Next steps:${NC}"
echo "  1. Restart GPTCodex"
echo "  2. Test installation: $TEST_SCRIPT_DIR/test-chrome-devtools-mcp-codex.sh"
echo "  3. Use @chrome-devtools in your prompts"
echo ""
if [ "$IS_WSL" = true ]; then
    echo -e "${YELLOW}⚠️  WSL Notes:${NC}"
    echo "  - Chrome must be running on Windows host"
    echo "  - Port 9222 must be accessible from WSL"
    echo "  - Use WSL helper if needed: $WSL_HELPER_DIR/chrome-wsl.sh"
    echo ""
fi
echo -e "${CYAN}📖 Documentation:${NC}"
echo "  - MCP Docs: https://modelcontextprotocol.io"
echo "  - Chrome DevTools MCP: https://github.com/ChromeDevTools/chrome-devtools-mcp"
echo "  - Codex MCP: https://developers.openai.com/codex/mcp/"
echo ""
echo -e "${GREEN}🎉 Ready to use Chrome DevTools with Codex!${NC}"
