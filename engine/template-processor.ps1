# SpecOps v2 Template Processor (PowerShell)
# Processes .template files replacing {{PLACEHOLDERS}} with actual versions from versions.toon

param(
    [string]$VersionsFile = "",
    [string]$TemplateDir = "",
    [string]$OutputDir = "",
    [switch]$DryRun,
    [switch]$Verbose
)

$ErrorActionPreference = "Stop"

# Get script directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$SpecOpsRoot = Split-Path -Parent $ScriptDir

# Set defaults
if ([string]::IsNullOrWhiteSpace($VersionsFile)) {
    $VersionsFile = Join-Path $SpecOpsRoot "install\config\versions.toon"
}
if ([string]::IsNullOrWhiteSpace($TemplateDir)) {
    $TemplateDir = Join-Path $SpecOpsRoot "modules\core\templates"
}

# Version variables (loaded from versions.toon)
$Versions = @{}

Write-Host "🚀 SpecOps v2 Template Processor" -ForegroundColor Cyan
Write-Host "================================" -ForegroundColor Cyan
Write-Host ""

# Load versions from versions.toon
function Load-Versions {
    if (-not (Test-Path $VersionsFile)) {
        Write-Host "❌ versions.toon not found at $VersionsFile" -ForegroundColor Red
        exit 1
    }

    Write-Host "📚 Loading versions from $VersionsFile" -ForegroundColor Cyan

    $content = Get-Content -Path $VersionsFile -Raw
    $lines = $content -split "`n"

    $inPlaceholdersSection = $false
    foreach ($line in $lines) {
        $line = $line.Trim()

        # Detect section start
        if ($line -eq "@template_placeholders") {
            $inPlaceholdersSection = $true
            continue
        }

        # Detect section end
        if ($line -match "^@" -and $line -ne "@template_placeholders" -and $inPlaceholdersSection) {
            break
        }

        # Parse key: value pairs
        if ($inPlaceholdersSection -and $line -match '^([A-Z_]+):\s*"(.+)"') {
            $key = $matches[1]
            $value = $matches[2]
            $Versions[$key] = $value
            if ($Verbose) {
                Write-Host "  ✓ $key = $value" -ForegroundColor Green
            }
        }
    }

    Write-Host "✅ Loaded $($Versions.Count) version variables" -ForegroundColor Green
    Write-Host ""
}

# Process a template file
function Process-Template {
    param([string]$TemplateFile)

    $outputFile = $TemplateFile -replace '\.template$', ''

    if (-not [string]::IsNullOrWhiteSpace($OutputDir)) {
        $basename = Split-Path -Leaf $outputFile
        $outputFile = Join-Path $OutputDir $basename
    }

    if ($Verbose) {
        Write-Host "Processing: $TemplateFile" -ForegroundColor Cyan
        Write-Host "Output to: $outputFile" -ForegroundColor Cyan
    } else {
        Write-Host "Processing: $(Split-Path -Leaf $TemplateFile)" -ForegroundColor Cyan
    }

    # Read template content
    $content = Get-Content -Path $TemplateFile -Raw

    # Replace all {{PLACEHOLDER}} with actual values
    foreach ($key in $Versions.Keys) {
        $value = $Versions[$key]
        $placeholder = "{{$key}}"

        if ($content -match [regex]::Escape($placeholder)) {
            $count = ([regex]::Matches($content, [regex]::Escape($placeholder))).Count
            $content = $content -replace [regex]::Escape($placeholder), $value

            if ($Verbose -and $count -gt 0) {
                Write-Host "  ✓ Replaced $placeholder ($count occurrences) → $value" -ForegroundColor Green
            }
        }
    }

    # Check for unreplaced placeholders
    $unreplaced = [regex]::Matches($content, '{{[A-Z_]+}}') | ForEach-Object { $_.Value } | Select-Object -Unique

    if ($unreplaced) {
        Write-Host "  ⚠️  Warning: Unreplaced placeholders found:" -ForegroundColor Yellow
        foreach ($placeholder in $unreplaced) {
            Write-Host "    - $placeholder" -ForegroundColor Yellow
        }
    }

    # Write output
    if ($DryRun) {
        Write-Host "  [DRY RUN] Would write to: $outputFile" -ForegroundColor Yellow
    } else {
        # Create output directory if needed
        $outputDir = Split-Path -Parent $outputFile
        if (-not (Test-Path $outputDir)) {
            New-Item -ItemType Directory -Path $outputDir -Force | Out-Null
        }

        Set-Content -Path $outputFile -Value $content -NoNewline
        Write-Host "  ✅ Written to: $outputFile" -ForegroundColor Green
    }

    Write-Host ""
}

# Main
Load-Versions

# Find all .template files
Write-Host "🔍 Searching for .template files in $TemplateDir" -ForegroundColor Cyan
Write-Host ""

$templateFiles = Get-ChildItem -Path $TemplateDir -Filter "*.template" -Recurse -File

if ($templateFiles.Count -eq 0) {
    Write-Host "⚠️  No .template files found" -ForegroundColor Yellow
    exit 0
}

Write-Host "Found $($templateFiles.Count) template files" -ForegroundColor Green
Write-Host ""

# Process each template
foreach ($templateFile in $templateFiles) {
    Process-Template -TemplateFile $templateFile.FullName
}

# Summary
Write-Host "================================" -ForegroundColor Cyan
if ($DryRun) {
    Write-Host "✨ Dry run complete! No files were modified." -ForegroundColor Green
} else {
    Write-Host "✨ Template processing complete!" -ForegroundColor Green
}
Write-Host ""
Write-Host "Processed $($templateFiles.Count) files" -ForegroundColor Cyan
