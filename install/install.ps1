# SpecOps v2 Installer for Windows (PowerShell)
# Installs command loaders for Claude Code and GPTCodex

param(
    [string]$ProjectRoot = (Get-Location).Path,
    [switch]$ClaudeOnly,
    [switch]$CodexOnly,
    [switch]$Force,
    [switch]$SkipConfig
)

Write-Host "🚀 SpecOps v2 Installer" -ForegroundColor Cyan
Write-Host "========================" -ForegroundColor Cyan
Write-Host ""

# Detect SpecOps v2 location
$SpecOpsPath = Join-Path $PSScriptRoot ""
if (-not (Test-Path $SpecOpsPath)) {
    Write-Host "❌ Error: SpecOps v2 not found at $SpecOpsPath" -ForegroundColor Red
    exit 1
}

Write-Host "📦 SpecOps v2 found at: $SpecOpsPath" -ForegroundColor Green
Write-Host "🎯 Installing to project: $ProjectRoot" -ForegroundColor Green
Write-Host ""

# Interactive System Configuration
function Configure-System {
    Write-Host "⚙️  System Configuration" -ForegroundColor Cyan
    Write-Host "========================" -ForegroundColor Cyan
    Write-Host ""
    Write-Host "Let's configure SpecOps v2 for your preferences." -ForegroundColor Yellow
    Write-Host ""

    # User Name
    $UserName = Read-Host "Your name (e.g., Wili, Juan)"
    if ([string]::IsNullOrWhiteSpace($UserName)) {
        $UserName = "User"
    }

    # Skill Level
    Write-Host ""
    Write-Host "Select your skill level:"
    Write-Host "  1) beginner"
    Write-Host "  2) intermediate"
    Write-Host "  3) advanced"
    Write-Host "  4) expert"
    $skillChoice = Read-Host "Choice [1-4] (default: 2)"
    if ([string]::IsNullOrWhiteSpace($skillChoice)) { $skillChoice = "2" }
    $SkillLevel = switch ($skillChoice) {
        "1" { "beginner" }
        "2" { "intermediate" }
        "3" { "advanced" }
        "4" { "expert" }
        default { "intermediate" }
    }

    # Communication Language
    Write-Host ""
    Write-Host "Select your preferred AI communication language:"
    Write-Host "  1) español"
    Write-Host "  2) english"
    Write-Host "  3) português"
    Write-Host "  4) français"
    $commLangChoice = Read-Host "Choice [1-4] (default: 1)"
    if ([string]::IsNullOrWhiteSpace($commLangChoice)) { $commLangChoice = "1" }
    $CommLang = switch ($commLangChoice) {
        "1" { "español" }
        "2" { "english" }
        "3" { "português" }
        "4" { "français" }
        default { "español" }
    }

    # Document Output Language
    Write-Host ""
    Write-Host "Select your preferred document output language:"
    Write-Host "  1) español"
    Write-Host "  2) english"
    Write-Host "  3) português"
    Write-Host "  4) français"
    $docLangChoice = Read-Host "Choice [1-4] (default: 1)"
    if ([string]::IsNullOrWhiteSpace($docLangChoice)) { $docLangChoice = "1" }
    $DocLang = switch ($docLangChoice) {
        "1" { "español" }
        "2" { "english" }
        "3" { "português" }
        "4" { "français" }
        default { "español" }
    }

    # Timezone
    Write-Host ""
    $Timezone = Read-Host "Your timezone (e.g., Europe/Madrid, America/New_York, UTC) [default: UTC]"
    if ([string]::IsNullOrWhiteSpace($Timezone)) {
        $Timezone = "UTC"
    }

    Write-Host ""
    Write-Host "✅ Configuration captured!" -ForegroundColor Green
    Write-Host ""

    # Create system.toon from template
    $SystemSource = Join-Path $SpecOpsPath "config\system.toon"
    $SystemDest = Join-Path $ProjectRoot ".specops\system.toon"

    # Create .specops directory
    $SpecOpsConfigDir = Join-Path $ProjectRoot ".specops"
    if (-not (Test-Path $SpecOpsConfigDir)) {
        New-Item -ItemType Directory -Path $SpecOpsConfigDir -Force | Out-Null
    }

    # Read template and replace placeholders
    $systemContent = Get-Content -Path $SystemSource -Raw
    $systemContent = $systemContent -replace '\{USER_NAME\}', $UserName
    $systemContent = $systemContent -replace '\{SKILL_LEVEL\}', $SkillLevel
    $systemContent = $systemContent -replace '\{COMMUNICATION_LANGUAGE\}', $CommLang
    $systemContent = $systemContent -replace '\{DOCUMENT_OUTPUT_LANGUAGE\}', $DocLang
    $systemContent = $systemContent -replace '\{TIMEZONE\}', $Timezone

    # Write configured system.toon
    Set-Content -Path $SystemDest -Value $systemContent -NoNewline

    Write-Host "✅ Created .specops/system.toon with your preferences" -ForegroundColor Green
    Write-Host ""
}

# Run system configuration if not skipped
if (-not $SkipConfig) {
    $SystemDest = Join-Path $ProjectRoot ".specops\system.toon"
    if (Test-Path $SystemDest) {
        Write-Host "⚠️  .specops/system.toon already exists." -ForegroundColor Yellow
        $reconfigure = Read-Host "Reconfigure? [y/N]"
        if ($reconfigure -eq "y" -or $reconfigure -eq "Y") {
            Configure-System
        } else {
            Write-Host "Skipping configuration. Edit .specops/system.toon manually if needed." -ForegroundColor Yellow
            Write-Host ""
        }
    } else {
        Configure-System
    }
}

# Install Claude Code commands
if (-not $CodexOnly) {
    Write-Host "📝 Installing Claude Code commands..." -ForegroundColor Yellow

    $ClaudeCommandsSource = Join-Path $SpecOpsPath "claude"
    $ClaudeCommandsDest = Join-Path $ProjectRoot ".claude\commands\specops"

    if (Test-Path $ClaudeCommandsDest) {
        if ($Force) {
            Write-Host "⚠️  Removing existing Claude commands..." -ForegroundColor Yellow
            Remove-Item $ClaudeCommandsDest -Recurse -Force
        } else {
            Write-Host "⚠️  Claude commands already exist. Use -Force to overwrite." -ForegroundColor Yellow
        }
    }

    if (-not (Test-Path $ClaudeCommandsDest) -or $Force) {
        # Create destination directory
        New-Item -ItemType Directory -Path $ClaudeCommandsDest -Force | Out-Null

        # Copy all command files
        Copy-Item -Path "$ClaudeCommandsSource\*" -Destination $ClaudeCommandsDest -Recurse -Force

        # Count installed files
        $CommandCount = (Get-ChildItem -Path $ClaudeCommandsDest -Recurse -Filter "*.md" | Measure-Object).Count
        Write-Host "✅ Installed $CommandCount Claude commands to .claude/commands/specops/" -ForegroundColor Green
    }
}

# Install GPTCodex prompts
if (-not $ClaudeOnly) {
    Write-Host ""
    Write-Host "📝 Installing GPTCodex prompts..." -ForegroundColor Yellow

    $CodexPromptsSource = Join-Path $SpecOpsPath "codex"
    $CodexPromptsDest = Join-Path $ProjectRoot "prompts"

    # Create destination directory if it doesn't exist
    if (-not (Test-Path $CodexPromptsDest)) {
        New-Item -ItemType Directory -Path $CodexPromptsDest -Force | Out-Null
    }

    # Copy all prompt files
    $PromptFiles = Get-ChildItem -Path $CodexPromptsSource -Filter "*.md" -Recurse
    $InstalledCount = 0

    foreach ($PromptFile in $PromptFiles) {
        $DestFile = Join-Path $CodexPromptsDest $PromptFile.Name

        if ((Test-Path $DestFile) -and -not $Force) {
            Write-Host "⚠️  Skipping $($PromptFile.Name) (already exists, use -Force to overwrite)" -ForegroundColor Yellow
        } else {
            Copy-Item -Path $PromptFile.FullName -Destination $DestFile -Force
            $InstalledCount++
        }
    }

    Write-Host "✅ Installed $InstalledCount GPTCodex prompts to prompts/" -ForegroundColor Green
}

# Install .specops/config.toon
Write-Host ""
Write-Host "📝 Installing SpecOps configuration..." -ForegroundColor Yellow

$ConfigSource = Join-Path $SpecOpsPath "config\config.toon"
$ConfigDest = Join-Path $ProjectRoot ".specops\config.toon"

if (Test-Path $ConfigDest) {
    Write-Host "⚠️  .specops/config.toon already exists. Skipping (edit manually if needed)." -ForegroundColor Yellow
} else {
    # Create .specops directory
    $SpecOpsConfigDir = Join-Path $ProjectRoot ".specops"
    if (-not (Test-Path $SpecOpsConfigDir)) {
        New-Item -ItemType Directory -Path $SpecOpsConfigDir -Force | Out-Null
    }

    # Copy config
    Copy-Item -Path $ConfigSource -Destination $ConfigDest -Force
    Write-Host "✅ Installed .specops/config.toon" -ForegroundColor Green
}

# Summary
Write-Host ""
Write-Host "========================" -ForegroundColor Cyan
Write-Host "✨ Installation Complete!" -ForegroundColor Green
Write-Host ""
Write-Host "📚 Available Commands:" -ForegroundColor Cyan
Write-Host ""
Write-Host "  Claude Code:" -ForegroundColor Yellow
Write-Host "  - /product-brief        Create product brief"
Write-Host "  - /architecture         Design architecture"
Write-Host "  - /dev-story            Implement user story"
Write-Host "  - /quality-gate         Validate quality"
Write-Host "  - /code-review          Review code"
Write-Host "  - /brainstorming        Creative brainstorming"
Write-Host "  - /design-thinking      Human-centered design"
Write-Host ""
Write-Host "  GPTCodex:" -ForegroundColor Yellow
Write-Host "  - @specops-core-workflows-product-brief"
Write-Host "  - @specops-core-workflows-architecture"
Write-Host "  - @specops-core-workflows-dev-story"
Write-Host "  - @specops-core-agents-go-expert"
Write-Host "  - @specops-core-agents-svelte-expert"
Write-Host "  - @specops-creative-workflows-brainstorming"
Write-Host ""
Write-Host "📖 Next Steps:" -ForegroundColor Cyan
if (-not $SkipConfig) {
    Write-Host "  1. Review .specops/system.toon (your preferences)"
    Write-Host "  2. Edit .specops/config.toon with your project details"
    Write-Host "  3. Run /product-brief (Claude) or @specops-core-workflows-product-brief (Codex)"
    Write-Host "  4. Follow the workflow: brief → architecture → dev-story → quality-gate → review"
} else {
    Write-Host "  1. Edit .specops/system.toon with your preferences (name, language, etc.)"
    Write-Host "  2. Edit .specops/config.toon with your project details"
    Write-Host "  3. Run /product-brief (Claude) or @specops-core-workflows-product-brief (Codex)"
    Write-Host "  4. Follow the workflow: brief → architecture → dev-story → quality-gate → review"
}
Write-Host ""
Write-Host "🎯 Happy coding with SpecOps v2!" -ForegroundColor Green
