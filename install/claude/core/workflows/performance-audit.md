---
description: 'Comprehensive performance audit analyzing backend, frontend, database, and infrastructure performance'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/performance-audit.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @performance_thresholds)
4. EXECUTE the workflow following these rules:
   a. AUDIT backend performance (API response times, throughput)
   b. AUDIT frontend performance (Core Web Vitals, bundle size)
   c. AUDIT database performance (query execution, N+1 detection)
   d. AUDIT infrastructure (Docker metrics, resource usage)
   e. ANALYZE performance bottlenecks
   f. GENERATE recommendations with priorities
   g. PROVIDE optimization strategies
   h. CALCULATE performance score (0-100)
5. CONSULT performance-expert agent throughout
6. OUTPUT: Detailed performance report with actionable fixes
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for comprehensive performance auditing.

**Performance Audits:**

| Area | Metrics | Threshold |
|------|---------|-----------|
| **Backend** | Response time, Throughput | < 100ms avg, > 1000 req/s |
| **Frontend** | LCP, FID, CLS | LCP < 2.5s, FID < 100ms, CLS < 0.1 |
| **Database** | Query time, Connection pool | < 50ms avg |
| **Infrastructure** | CPU, Memory, Disk I/O | < 70% usage |

**Core Web Vitals:**
- **LCP** (Largest Contentful Paint): < 2.5s (Good), 2.5-4s (Needs Improvement), > 4s (Poor)
- **FID** (First Input Delay): < 100ms (Good), 100-300ms (Needs Improvement), > 300ms (Poor)
- **CLS** (Cumulative Layout Shift): < 0.1 (Good), 0.1-0.25 (Needs Improvement), > 0.25 (Poor)

**Additional Metrics:**
- **TTFB** (Time to First Byte): < 200ms
- **FCP** (First Contentful Paint): < 1.8s
- **TTI** (Time to Interactive): < 3.8s
- **Bundle Size**: < 200KB initial (gzipped)

**Common Performance Issues Detected:**

| Issue | Impact | Auto-Fix |
|-------|--------|----------|
| N+1 queries | HIGH | Add Preload() to GORM queries |
| Missing indexes | HIGH | Generate migration with indexes |
| Large bundle size | MEDIUM | Enable code splitting |
| Unoptimized images | MEDIUM | Suggest image optimization |
| Missing caching headers | LOW | Add Cache-Control headers |
| Blocking scripts | MEDIUM | Add async/defer attributes |

**Performance Score:**
```
100 - (backend_penalty + frontend_penalty + database_penalty)

Penalties:
- Response time > 100ms: -5 per 50ms
- LCP > 2.5s: -10 per second
- N+1 query: -15 each
- Missing index: -10 each
- Bundle > 200KB: -5 per 50KB
```

**Outputs:**
- performance-report.md with all metrics
- Performance score (0-100)
- Bottleneck analysis
- Prioritized recommendations
- Auto-fix suggestions
- Lighthouse report (frontend)
- Query analysis (database)

**Example Report:**
```markdown
## Performance Audit Report

**Overall Score:** 78/100 ⚠️

### Backend Performance
- ✅ Average response time: 85ms
- ⚠️ P95 response time: 450ms (threshold: 200ms)
- ✅ Throughput: 1,200 req/s

### Frontend Performance
- ⚠️ LCP: 3.2s (threshold: 2.5s)
- ✅ FID: 45ms
- ✅ CLS: 0.05
- ❌ Bundle size: 350KB (threshold: 200KB)

### Database Performance
- ❌ 3 N+1 queries detected
- ⚠️ 5 missing indexes
- ✅ Average query time: 35ms

### Top Recommendations
1. [CRITICAL] Fix N+1 queries in UserHandler (add Preload)
2. [HIGH] Add index on users.email (20x faster lookups)
3. [MEDIUM] Enable code splitting (reduce bundle by 40%)
```

**Prerequisites:**
- Application running (backend + frontend)
- Database populated with realistic data
- Lighthouse CLI installed (for frontend audit)

**Next Steps After Completion:**
- Review performance-report.md
- Fix CRITICAL and HIGH issues first
- Apply auto-fix suggestions
- Re-run audit after optimizations
- Monitor in production with similar tools
