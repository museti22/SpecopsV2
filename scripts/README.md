# SpecOps v2 - Scripts

Scripts de automatización y validación para SpecOps v2.

---

## 📜 Scripts Disponibles

### `validate-versions.sh`

Script de validación automática de versiones que asegura consistencia con `install/config/versions.toon`.

#### Uso

**Validar versiones:**
```bash
./scripts/validate-versions.sh
```

**Validar y corregir automáticamente:**
```bash
./scripts/validate-versions.sh --fix
```

**Modo CI (retorna exit code 1 si hay errores):**
```bash
./scripts/validate-versions.sh --ci
```

**En Windows:**
```cmd
scripts\validate-versions.bat
scripts\validate-versions.bat --fix
```

#### Qué Valida

El script verifica que todas las referencias de versiones en archivos `.md`, `.toon`, `.yaml` y `.yml` coincidan con las versiones oficiales definidas en `install/config/versions.toon`:

- ✅ **Go**: Detecta `Go 1.21+`, `Go 1.22+`, etc. → Debe ser `Go 1.25.4`
- ✅ **Node.js**: Detecta `Node.js 20+`, `Node.js 22+` → Debe ser `Node.js 24.11.1`
- ✅ **PostgreSQL**: Detecta `PostgreSQL 14+`, `15+`, `16+` → Debe ser `PostgreSQL 17.2`
- ✅ **Fiber**: Detecta `Fiber v2` → Debe ser `Fiber v3.0.0-beta.3`
- ✅ **GORM**: Detecta GORM sin versión → Debe ser `GORM v1.25.12`
- ⚠️ **Svelte**: Detecta `Svelte 5` genérico → Recomienda `Svelte 5.17.3`
- ⚠️ **SvelteKit**: Detecta `SvelteKit 2.x` → Recomienda `SvelteKit 2.17.3`

#### Archivos Excluidos

- `CLAUDE.md` (contiene ejemplos de versiones incorrectas como anti-patterns)
- `VERSION-CORRECTIONS-REPORT.md` (reporte histórico)
- `IMPROVEMENTS-REPORT.md` (documentación de mejoras)
- Directorios: `.git`, `node_modules`, `vendor`, `dist`, `build`

#### Salida

**Modo Validación:**
```
╔════════════════════════════════════════════════════════════╗
║         SpecOps v2 - Version Validation Script           ║
╚════════════════════════════════════════════════════════════╝

Mode: validate

✓ Loading version definitions from install/config/versions.toon

Official Versions:
  Go:         1.25.4
  Node.js:    24.11.1
  PostgreSQL: 17.2
  Fiber:      3.0.0-beta.3
  GORM:       1.25.12
  Svelte:     5.17.3
  SvelteKit:  2.17.3

Scanning files...

./docs/DOCKER.md
  ✗ Found outdated Go version (should be 1.25.4)

╔════════════════════════════════════════════════════════════╗
║                         Summary                            ║
╚════════════════════════════════════════════════════════════╝

Files checked:    125
Issues found:     1

✗ Found 1 version inconsistencies.
Run with --fix to automatically correct them.
```

**Modo Fix:**
```
./docs/DOCKER.md
  ✗ Found outdated Go version (should be 1.25.4)
  ✓ Fixed

Files checked:    125
Issues found:     1
Files fixed:      1

⚠ Fixed 1 files. Please review changes.
```

#### Integración con CI/CD

El script está integrado en GitHub Actions (`.github/workflows/version-validation.yml`):

- ✅ Se ejecuta automáticamente en push a `main` o `develop`
- ✅ Se ejecuta en pull requests
- ✅ Falla el build si encuentra inconsistencias
- ✅ Comenta en el PR con instrucciones de corrección

#### Desarrollo

**Requisitos:**
- Bash 4.0+
- `grep`, `sed`, `find` (incluidos en Git Bash en Windows)

**Añadir Nueva Validación:**

1. Extraer versión de `versions.toon`:
```bash
NEW_VERSION=$(grep -A 2 "framework:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
```

2. Añadir validación en función `check_file()`:
```bash
# Check for outdated Framework versions
if grep -qE "Framework (1|2)(\+)?" "$file" 2>/dev/null; then
    issues=$((issues + 1))
    file_issues="${file_issues}\n  ${RED}✗${NC} Found outdated Framework version (should be $NEW_VERSION)"
fi
```

3. Añadir corrección en función `fix_file()`:
```bash
# Fix Framework versions
sed -i "s/Framework 1+/Framework $NEW_VERSION/g" "$file"
sed -i "s/Framework 2+/Framework $NEW_VERSION/g" "$file"
```

---

## 🔄 Flujo de Trabajo Recomendado

### Para Desarrolladores

1. **Antes de commit:**
   ```bash
   ./scripts/validate-versions.sh
   ```

2. **Si hay errores, corregir automáticamente:**
   ```bash
   ./scripts/validate-versions.sh --fix
   git add .
   git commit -m "fix: correct version inconsistencies"
   ```

### Para Mantenedores

1. **Al actualizar versiones en `versions.toon`:**
   ```bash
   # Editar install/config/versions.toon
   vim install/config/versions.toon

   # Aplicar cambios automáticamente
   ./scripts/validate-versions.sh --fix

   # Revisar cambios
   git diff

   # Commit
   git add .
   git commit -m "chore: update framework versions to X.Y.Z"
   ```

2. **Verificar consistencia completa:**
   ```bash
   ./scripts/validate-versions.sh
   ```

---

## 📊 Estadísticas

**Primera ejecución (2025-11-19):**
- Archivos escaneados: 125
- Inconsistencias encontradas: 47
- Archivos corregidos: 11

**Tiempo de ejecución:** ~2 segundos

**Cobertura:** 100% de archivos `.md`, `.toon`, `.yaml`, `.yml`

---

## 🚀 Próximos Pasos

Ver `IMPROVEMENTS-REPORT.md` para mejoras planificadas:
- [ ] Template Variables System (eliminar necesidad de script para templates)
- [ ] Knowledge Base Validation
- [ ] CLI Tool integrado

---

**Última actualización:** 2025-11-19
**Mantenedor:** SpecOps v2 Team
