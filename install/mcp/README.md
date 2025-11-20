# MCP Chrome DevTools Installers

Instaladores de **Chrome DevTools MCP** (Model Context Protocol) para SpecOps v2.

## 📦 Archivos

### Para Claude Code
- **`install-chrome-devtools-mcp.sh`** - Linux/Mac/WSL
- **`install-chrome-devtools-mcp.ps1`** - Windows PowerShell

### Para GPTCodex
- **`install-chrome-devtools-mcp-codex.sh`** - Linux/Mac/WSL

## 🚀 Uso Rápido

### Claude Code

**Linux/Mac/WSL:**
```bash
./install-chrome-devtools-mcp.sh
```

**Windows:**
```powershell
.\install-chrome-devtools-mcp.ps1
```

### GPTCodex

**Linux/Mac/WSL:**
```bash
./install-chrome-devtools-mcp-codex.sh
```

## ✅ Verificación

**Claude Code:**
```bash
claude mcp list | grep chrome-devtools
```

**GPTCodex:**
```bash
cat ~/.codex/config.toml | grep chrome-devtools
```

## 🐧 WSL Support

Los instaladores detectan automáticamente WSL y configuran:
- Chrome helper script para lanzar Chrome desde WSL
- Port forwarding automático (WSL2)
- Paths correctos para Windows/Linux

**Helper creado en:** `~/.specops/mcp/chrome-wsl.sh`

## 📖 Documentación

Ver documentación completa: `../../docs/E2E-TESTING.md`

## 🔧 Troubleshooting

**MCP no aparece:**
```bash
# Reiniciar Claude Code o GPTCodex
# Verificar instalación
npm list -g chrome-devtools-mcp
```

**Chrome not found (WSL):**
```bash
# Instalar Chrome en Windows host
# Verificar acceso desde WSL
which chrome.exe
```

## 🎯 Próximos Pasos

Después de instalar MCP:
1. Reiniciar IDE (Claude Code o GPTCodex)
2. Usar en workflow: `/e2e-verification`
3. MCP se activa automáticamente para tests E2E
