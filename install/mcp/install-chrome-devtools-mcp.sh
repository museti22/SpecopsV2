#!/usr/bin/env bash
# SpecOps v2 - MCP Chrome DevTools Installer
# Installs Chrome DevTools MCP for Claude Code with WSL support

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

# Detect environment
IS_WSL=false
IS_WINDOWS=false
IS_MACOS=false
IS_LINUX=false

if grep -qi microsoft /proc/version 2>/dev/null; then
    IS_WSL=true
    echo -e "${CYAN}🐧 Detected: WSL (Windows Subsystem for Linux)${NC}"
elif [[ "$OSTYPE" == "msys" || "$OSTYPE" == "win32" ]]; then
    IS_WINDOWS=true
    echo -e "${CYAN}🪟 Detected: Windows (Git Bash/MSYS)${NC}"
elif [[ "$OSTYPE" == "darwin"* ]]; then
    IS_MACOS=true
    echo -e "${CYAN}🍎 Detected: macOS${NC}"
else
    IS_LINUX=true
    echo -e "${CYAN}🐧 Detected: Linux${NC}"
fi

echo -e "${CYAN}🚀 MCP Chrome DevTools Installer${NC}"
echo -e "${CYAN}==================================${NC}"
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

# Check npm
if ! check_prerequisite "npm" "npm" "https://nodejs.org"; then
    MISSING_DEPS=true
fi

# Check npx
if ! check_prerequisite "npx" "npx" "https://nodejs.org"; then
    MISSING_DEPS=true
fi

# Check Claude CLI
if ! check_prerequisite "claude" "Claude CLI" "https://docs.anthropic.com/claude/docs/claude-cli"; then
    MISSING_DEPS=true
    echo -e "${YELLOW}   Install with: npm install -g @anthropic-ai/claude${NC}"
fi

echo ""

if [ "$MISSING_DEPS" = true ]; then
    echo -e "${RED}❌ Missing required dependencies${NC}"
    echo -e "${YELLOW}Please install missing dependencies and run this script again${NC}"
    exit 1
fi

# WSL-specific checks
if [ "$IS_WSL" = true ]; then
    echo -e "${CYAN}🐧 WSL Environment Detected${NC}"
    echo -e "${YELLOW}⚠️  Important WSL considerations:${NC}"
    echo -e "  1. Chrome must be installed on Windows host"
    echo -e "  2. WSL2 networking must be configured"
    echo -e "  3. Port forwarding may be needed"
    echo ""

    # Check if Chrome is accessible
    if ! command -v chrome.exe &> /dev/null && ! command -v google-chrome &> /dev/null; then
        echo -e "${YELLOW}⚠️  Chrome not detected in WSL${NC}"
        echo -e "${YELLOW}   Install Chrome on Windows: https://www.google.com/chrome/${NC}"
        echo ""
    else
        echo -e "${GREEN}✅ Chrome accessible from WSL${NC}"
        echo ""
    fi
fi

# Install Chrome DevTools MCP
echo -e "${CYAN}📦 Installing Chrome DevTools MCP...${NC}"
echo ""

# Method 1: Official Google Chrome DevTools MCP (recommended)
echo -e "${CYAN}Installing official Chrome DevTools MCP...${NC}"

if claude mcp add chrome-devtools npx chrome-devtools-mcp@latest; then
    echo -e "${GREEN}✅ Chrome DevTools MCP installed successfully${NC}"
else
    echo -e "${RED}❌ Installation failed${NC}"
    echo -e "${YELLOW}Trying alternative installation method...${NC}"
    echo ""

    # Method 2: Manual installation
    echo -e "${CYAN}Installing via npm globally...${NC}"
    if npm install -g chrome-devtools-mcp; then
        echo -e "${GREEN}✅ Installed via npm${NC}"
        echo -e "${YELLOW}⚠️  You may need to manually configure Claude Code${NC}"
    else
        echo -e "${RED}❌ Installation failed${NC}"
        exit 1
    fi
fi

echo ""

# Verify installation
echo -e "${CYAN}🔍 Verifying installation...${NC}"
echo ""

if claude mcp list | grep -q "chrome-devtools"; then
    echo -e "${GREEN}✅ Chrome DevTools MCP is registered with Claude Code${NC}"
else
    echo -e "${YELLOW}⚠️  Chrome DevTools MCP not found in Claude MCP list${NC}"
    echo -e "${YELLOW}   You may need to restart Claude Code${NC}"
fi

echo ""

# WSL-specific configuration
if [ "$IS_WSL" = true ]; then
    echo -e "${CYAN}🔧 WSL-specific configuration...${NC}"
    echo ""

    # Create WSL helper script
    WSL_HELPER_DIR="$HOME/.specops/mcp"
    mkdir -p "$WSL_HELPER_DIR"

    cat > "$WSL_HELPER_DIR/chrome-wsl.sh" << 'EOF'
#!/usr/bin/env bash
# Helper script to launch Chrome from WSL

if command -v chrome.exe &> /dev/null; then
    chrome.exe "$@"
elif command -v google-chrome &> /dev/null; then
    google-chrome "$@"
elif [ -f "/mnt/c/Program Files/Google/Chrome/Application/chrome.exe" ]; then
    "/mnt/c/Program Files/Google/Chrome/Application/chrome.exe" "$@"
else
    echo "Chrome not found. Please install Chrome on Windows."
    exit 1
fi
EOF

    chmod +x "$WSL_HELPER_DIR/chrome-wsl.sh"

    echo -e "${GREEN}✅ Created WSL Chrome helper: $WSL_HELPER_DIR/chrome-wsl.sh${NC}"
    echo ""
fi

# Create test script
echo -e "${CYAN}📝 Creating test script...${NC}"
echo ""

TEST_SCRIPT_DIR="$HOME/.specops/mcp"
mkdir -p "$TEST_SCRIPT_DIR"

cat > "$TEST_SCRIPT_DIR/test-chrome-devtools-mcp.sh" << 'EOF'
#!/usr/bin/env bash
# Test Chrome DevTools MCP installation

echo "🧪 Testing Chrome DevTools MCP..."
echo ""

# Check if MCP is registered
echo "1. Checking MCP registration..."
if claude mcp list | grep -q "chrome-devtools"; then
    echo "✅ Chrome DevTools MCP is registered"
else
    echo "❌ Chrome DevTools MCP not found"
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
    echo "✅ chrome-devtools-mcp executable works"
else
    echo "❌ chrome-devtools-mcp not working"
    exit 1
fi

echo ""
echo "✅ All tests passed!"
echo ""
echo "Next steps:"
echo "1. Restart Claude Code"
echo "2. Run a workflow that uses Chrome DevTools"
echo "3. Check that Chrome launches and connects"
EOF

chmod +x "$TEST_SCRIPT_DIR/test-chrome-devtools-mcp.sh"

echo -e "${GREEN}✅ Test script created: $TEST_SCRIPT_DIR/test-chrome-devtools-mcp.sh${NC}"
echo ""

# Summary
echo -e "${CYAN}==================================${NC}"
echo -e "${GREEN}✨ Installation Complete!${NC}"
echo ""
echo -e "${CYAN}📚 What was installed:${NC}"
echo "  - Chrome DevTools MCP server"
echo "  - Claude Code MCP integration"
if [ "$IS_WSL" = true ]; then
    echo "  - WSL Chrome helper script"
fi
echo "  - Test script"
echo ""
echo -e "${CYAN}🔧 Next steps:${NC}"
echo "  1. Restart Claude Code: Ctrl+C then restart"
echo "  2. Test installation: $TEST_SCRIPT_DIR/test-chrome-devtools-mcp.sh"
echo "  3. Use in workflows: /e2e-verification"
echo ""
if [ "$IS_WSL" = true ]; then
    echo -e "${YELLOW}⚠️  WSL Notes:${NC}"
    echo "  - Chrome must be running on Windows host"
    echo "  - Port 9222 (Chrome DevTools) must be accessible"
    echo "  - Use WSL helper: $WSL_HELPER_DIR/chrome-wsl.sh"
    echo ""
fi
echo -e "${CYAN}📖 Documentation:${NC}"
echo "  - MCP Docs: https://modelcontextprotocol.io"
echo "  - Chrome DevTools MCP: https://github.com/ChromeDevTools/chrome-devtools-mcp"
echo "  - Claude Code MCP: https://docs.anthropic.com/claude/docs/mcp"
echo ""
echo -e "${GREEN}🎉 Ready to test E2E workflows!${NC}"
