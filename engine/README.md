# SpecOps v2 Engine

## Template Processors

Los procesadores de templates permiten gestionar centralizadamente las versiones de todos los frameworks e infraestructura.

### Archivos

- **`template-processor.sh`** - Procesador para Linux/Mac/WSL
- **`template-processor.ps1`** - Procesador para Windows PowerShell
- **`engine.toon`** - Motor de ejecución de SpecOps v2
- **`parser.toon`** - Parser del formato TOON

### Uso Rápido

**Linux/Mac:**
```bash
# Procesar todos los templates con versiones actuales
./engine/template-processor.sh

# Ver qué haría sin modificar archivos
./engine/template-processor.sh --dry-run --verbose
```

**Windows:**
```powershell
# Procesar todos los templates con versiones actuales
.\engine\template-processor.ps1

# Ver qué haría sin modificar archivos
.\engine\template-processor.ps1 -DryRun -Verbose
```

### Cómo Funciona

1. **Lee versiones** desde `install/config/versions.toon`
2. **Busca templates** con extensión `.template` en `modules/core/templates/`
3. **Reemplaza placeholders** `{{VARIABLE}}` con valores reales
4. **Genera archivos** sin extensión `.template`

### Ejemplo

**Template:** `backend.dev.Dockerfile.template`
```dockerfile
ARG GO_VERSION={{GO_VERSION}}
FROM golang:${GO_VERSION}-alpine
```

**Versión en versions.toon:**
```toon
GO_VERSION: "1.25.4"
```

**Resultado:** `backend.dev.Dockerfile`
```dockerfile
ARG GO_VERSION=1.25.4
FROM golang:1.25.4-alpine
```

### Más Información

Ver documentación completa: `docs/VERSION-MANAGEMENT.md`
