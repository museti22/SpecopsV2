---
description: 'Load project context progressively with memory caching (30min TTL) to minimize token usage - v1.1.0 with OPTIMIZATION'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/context-load.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @caching_strategy)
4. EXECUTE the workflow following these rules:
   a. CHECK for cached context first (.specops/.cache/context-cache.json)
   b. VALIDATE cache age and checksum
   c. Use cached data if valid (30min TTL)
   d. Load fresh data if cache miss/expired
   e. Save to cache after loading
5. OUTPUT context data for use in other workflows
6. PERFORMANCE: 70% faster on cache hit (3s → 1s)
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for loading project context with caching.

**NEW in v1.1.0 (OPTIMIZATION):**
- Memory context caching with 30-minute TTL
- Checksum validation for cache invalidation
- 70% faster on cache hit (3s → 1s)
- JSON-based cache structure

**Prerequisites:**
- .specops/context/ directory exists
- project-summary.md, architecture-state.md available

**Outputs:**
- Loaded context data (project summary, architecture, decisions)
- Cache file (.specops/.cache/context-cache.json)
- Performance metrics

**Cache Structure:**
```json
{
  "project_summary": {
    "data": "<content>",
    "timestamp": <unix epoch>,
    "ttl": 1800,
    "checksum": "<hash>"
  }
}
```

**Next Steps After Completion:**
- Use loaded context in dev-story or other workflows
- Cache automatically expires after 30 minutes
