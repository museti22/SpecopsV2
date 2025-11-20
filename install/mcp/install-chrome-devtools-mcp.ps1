# SpecOps v2 - MCP Chrome DevTools Installer (PowerShell)
# Installs Chrome DevTools MCP for Claude Code on Windows

$ErrorActionPreference = "Stop"

Write-Host "🚀 MCP Chrome DevTools Installer" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "🪟 Detected: Windows" -ForegroundColor Cyan
Write-Host ""

# Check prerequisites
function Test-Command {
    param([string]$Command, [string]$Name, [string]$InstallUrl)

    if (Get-Command $Command -ErrorAction SilentlyContinue) {
        Write-Host "✅ $Name installed" -ForegroundColor Green
        return $true
    } else {
        Write-Host "❌ $Name not installed" -ForegroundColor Red
        if ($InstallUrl) {
            Write-Host "   Install from: $InstallUrl" -ForegroundColor Yellow
        }
        return $false
    }
}

Write-Host "📋 Checking prerequisites..." -ForegroundColor Cyan
Write-Host ""

$missingDeps = $false

# Check Node.js
if (-not (Test-Command "node" "Node.js" "https://nodejs.org")) {
    $missingDeps = $true
}

# Check npm
if (-not (Test-Command "npm" "npm" "https://nodejs.org")) {
    $missingDeps = $true
}

# Check npx
if (-not (Test-Command "npx" "npx" "https://nodejs.org")) {
    $missingDeps = $true
}

# Check Claude CLI
if (-not (Test-Command "claude" "Claude CLI" "https://docs.anthropic.com/claude/docs/claude-cli")) {
    $missingDeps = $true
    Write-Host "   Install with: npm install -g @anthropic-ai/claude" -ForegroundColor Yellow
}

Write-Host ""

if ($missingDeps) {
    Write-Host "❌ Missing required dependencies" -ForegroundColor Red
    Write-Host "Please install missing dependencies and run this script again" -ForegroundColor Yellow
    exit 1
}

# Check Chrome installation
Write-Host "🔍 Checking Chrome installation..." -ForegroundColor Cyan

$chromePaths = @(
    "${env:ProgramFiles}\Google\Chrome\Application\chrome.exe",
    "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe",
    "${env:LocalAppData}\Google\Chrome\Application\chrome.exe"
)

$chromeFound = $false
foreach ($path in $chromePaths) {
    if (Test-Path $path) {
        Write-Host "✅ Chrome found at: $path" -ForegroundColor Green
        $chromeFound = $true
        break
    }
}

if (-not $chromeFound) {
    Write-Host "⚠️  Chrome not detected" -ForegroundColor Yellow
    Write-Host "   Install Chrome: https://www.google.com/chrome/" -ForegroundColor Yellow
}

Write-Host ""

# Install Chrome DevTools MCP
Write-Host "📦 Installing Chrome DevTools MCP..." -ForegroundColor Cyan
Write-Host ""

Write-Host "Installing official Chrome DevTools MCP..." -ForegroundColor Cyan

try {
    # Method 1: Official installation via Claude CLI
    $output = claude mcp add chrome-devtools npx chrome-devtools-mcp@latest 2>&1
    Write-Host $output
    Write-Host "✅ Chrome DevTools MCP installed successfully" -ForegroundColor Green
} catch {
    Write-Host "❌ Installation failed" -ForegroundColor Red
    Write-Host "Trying alternative installation method..." -ForegroundColor Yellow
    Write-Host ""

    # Method 2: Manual installation via npm
    Write-Host "Installing via npm globally..." -ForegroundColor Cyan
    try {
        npm install -g chrome-devtools-mcp
        Write-Host "✅ Installed via npm" -ForegroundColor Green
        Write-Host "⚠️  You may need to manually configure Claude Code" -ForegroundColor Yellow
    } catch {
        Write-Host "❌ Installation failed" -ForegroundColor Red
        exit 1
    }
}

Write-Host ""

# Verify installation
Write-Host "🔍 Verifying installation..." -ForegroundColor Cyan
Write-Host ""

try {
    $mcpList = claude mcp list 2>&1 | Out-String
    if ($mcpList -match "chrome-devtools") {
        Write-Host "✅ Chrome DevTools MCP is registered with Claude Code" -ForegroundColor Green
    } else {
        Write-Host "⚠️  Chrome DevTools MCP not found in Claude MCP list" -ForegroundColor Yellow
        Write-Host "   You may need to restart Claude Code" -ForegroundColor Yellow
    }
} catch {
    Write-Host "⚠️  Could not verify MCP registration" -ForegroundColor Yellow
}

Write-Host ""

# Create test script
Write-Host "📝 Creating test script..." -ForegroundColor Cyan
Write-Host ""

$testScriptDir = Join-Path $env:USERPROFILE ".specops\mcp"
if (-not (Test-Path $testScriptDir)) {
    New-Item -ItemType Directory -Path $testScriptDir -Force | Out-Null
}

$testScript = @'
# Test Chrome DevTools MCP installation

Write-Host "🧪 Testing Chrome DevTools MCP..." -ForegroundColor Cyan
Write-Host ""

# Check if MCP is registered
Write-Host "1. Checking MCP registration..."
try {
    $mcpList = claude mcp list 2>&1 | Out-String
    if ($mcpList -match "chrome-devtools") {
        Write-Host "✅ Chrome DevTools MCP is registered" -ForegroundColor Green
    } else {
        Write-Host "❌ Chrome DevTools MCP not found" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "❌ Could not check MCP list" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "2. Checking npx availability..."
if (Get-Command npx -ErrorAction SilentlyContinue) {
    Write-Host "✅ npx is available" -ForegroundColor Green
} else {
    Write-Host "❌ npx not found" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "3. Checking chrome-devtools-mcp package..."
try {
    npx chrome-devtools-mcp --version 2>&1 | Out-Null
    Write-Host "✅ chrome-devtools-mcp executable works" -ForegroundColor Green
} catch {
    Write-Host "❌ chrome-devtools-mcp not working" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "✅ All tests passed!" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:"
Write-Host "1. Restart Claude Code"
Write-Host "2. Run a workflow that uses Chrome DevTools"
Write-Host "3. Check that Chrome launches and connects"
'@

$testScriptPath = Join-Path $testScriptDir "test-chrome-devtools-mcp.ps1"
Set-Content -Path $testScriptPath -Value $testScript

Write-Host "✅ Test script created: $testScriptPath" -ForegroundColor Green
Write-Host ""

# Summary
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "✨ Installation Complete!" -ForegroundColor Green
Write-Host ""
Write-Host "📚 What was installed:" -ForegroundColor Cyan
Write-Host "  - Chrome DevTools MCP server"
Write-Host "  - Claude Code MCP integration"
Write-Host "  - Test script"
Write-Host ""
Write-Host "🔧 Next steps:" -ForegroundColor Cyan
Write-Host "  1. Restart Claude Code: Ctrl+C then restart"
Write-Host "  2. Test installation: $testScriptPath"
Write-Host "  3. Use in workflows: /e2e-verification"
Write-Host ""
Write-Host "📖 Documentation:" -ForegroundColor Cyan
Write-Host "  - MCP Docs: https://modelcontextprotocol.io"
Write-Host "  - Chrome DevTools MCP: https://github.com/ChromeDevTools/chrome-devtools-mcp"
Write-Host "  - Claude Code MCP: https://docs.anthropic.com/claude/docs/mcp"
Write-Host ""
Write-Host "🎉 Ready to test E2E workflows!" -ForegroundColor Green
