# Dashboard / Admin Panel Template

@template_metadata
id: dashboard
name: Dashboard / Admin Panel
description: Data visualization and management dashboard with charts, tables, and real-time updates. Perfect for business intelligence, analytics platforms, and internal tools.
complexity: intermediate
estimated_setup_time: 8-10 minutes
recommended_for: Business intelligence, analytics platforms, admin panels, monitoring dashboards

@stack
backend:
  language: Go 1.25.4
  framework: Fiber v3.0.0-beta.3
  websockets: Fiber WebSocket support

frontend:
  language: TypeScript
  framework: Svelte 5.17.3 + SvelteKit 2.17.3
  charts: Chart.js + svelte-chartjs
  tables: TanStack Table (Svelte adapter)
  styling: Tailwind CSS v4.0.0-beta.8

database:
  engine: PostgreSQL 17.2
  orm: GORM v1.25.12

additional:
  real_time: WebSockets for live data
  export: CSV, PDF export capabilities
  authentication: JWT with role-based access

@features_included
- **Data Visualization:**
  - Line charts, bar charts, pie charts
  - Real-time chart updates
  - Customizable date ranges
  - Multiple metrics support

- **Data Tables:**
  - Sortable columns
  - Filterable data
  - Pagination
  - Search functionality
  - Row selection
  - Bulk actions

- **Dashboard Widgets:**
  - KPI cards (metrics, trends)
  - Activity feed
  - Recent items
  - Quick stats
  - Customizable layouts

- **Real-time Updates:**
  - WebSocket connection
  - Live data refresh
  - Notifications
  - Activity tracking

- **Export Capabilities:**
  - Export to CSV
  - Export to PDF
  - Scheduled reports

- **User Management:**
  - Role-based access control (Admin, User, Viewer)
  - Permission management
  - Activity logs

@directory_structure
```
{{project_name}}/
├── backend/
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── dashboard.go
│   │   │   ├── widget.go
│   │   │   └── metric.go
│   │   ├── application/
│   │   │   ├── dashboard_service.go
│   │   │   ├── metrics_service.go
│   │   │   └── websocket_service.go
│   │   └── presentation/
│   │       └── http/
│   │           ├── handlers/
│   │           │   ├── dashboard_handler.go
│   │           │   ├── metrics_handler.go
│   │           │   └── websocket_handler.go
│   │           └── middleware/
│   │               └── rbac.go
│   └── ...
├── frontend/
│   ├── src/
│   │   ├── routes/
│   │   │   ├── (dashboard)/
│   │   │   │   ├── +layout.svelte       # Dashboard layout
│   │   │   │   ├── +page.svelte         # Main dashboard
│   │   │   │   ├── analytics/
│   │   │   │   │   └── +page.svelte
│   │   │   │   ├── users/
│   │   │   │   │   └── +page.svelte
│   │   │   │   ├── settings/
│   │   │   │   │   └── +page.svelte
│   │   │   │   └── reports/
│   │   │   │       └── +page.svelte
│   │   │   └── login/
│   │   │       └── +page.svelte
│   │   └── lib/
│   │       ├── components/
│   │       │   ├── charts/
│   │       │   │   ├── LineChart.svelte
│   │       │   │   ├── BarChart.svelte
│   │       │   │   └── PieChart.svelte
│   │       │   ├── widgets/
│   │       │   │   ├── KPICard.svelte
│   │       │   │   ├── ActivityFeed.svelte
│   │       │   │   └── StatsCard.svelte
│   │       │   ├── tables/
│   │       │   │   └── DataTable.svelte
│   │       │   └── layout/
│   │       │       ├── Sidebar.svelte
│   │       │       └── TopBar.svelte
│   │       └── stores/
│   │           ├── websocket.ts
│   │           └── dashboard.ts
└── ...
```

@dashboard_pages
- **Main Dashboard (/)** - Overview with KPIs, charts, recent activity
- **Analytics (/analytics)** - Detailed charts and metrics
- **Users (/users)** - User management table
- **Reports (/reports)** - Report generation and history
- **Settings (/settings)** - Dashboard settings and preferences

@dashboard_layout_example
```svelte
<!-- src/routes/(dashboard)/+layout.svelte -->
<script lang="ts">
	import Sidebar from '$lib/components/layout/Sidebar.svelte';
	import TopBar from '$lib/components/layout/TopBar.svelte';
	import { websocketStore } from '$lib/stores/websocket';
	import { onMount } from 'svelte';

	onMount(() => {
		// Connect to WebSocket for real-time updates
		websocketStore.connect();
	});
</script>

<div class="dashboard-container">
	<Sidebar />
	<div class="main-content">
		<TopBar />
		<main>
			<slot />
		</main>
	</div>
</div>

<style>
	.dashboard-container {
		display: grid;
		grid-template-columns: 250px 1fr;
		height: 100vh;
	}

	.main-content {
		display: flex;
		flex-direction: column;
		overflow: hidden;
	}

	main {
		flex: 1;
		overflow-y: auto;
		padding: 2rem;
	}
</style>
```

@kpi_card_example
```svelte
<!-- src/lib/components/widgets/KPICard.svelte -->
<script lang="ts">
	export let title: string;
	export let value: number | string;
	export let trend: 'up' | 'down' | 'neutral' = 'neutral';
	export let trendValue: string;
	export let icon: string;
</script>

<div class="kpi-card">
	<div class="kpi-icon">{icon}</div>
	<div class="kpi-content">
		<h3>{title}</h3>
		<div class="kpi-value">{value}</div>
		<div class="kpi-trend" class:up={trend === 'up'} class:down={trend === 'down'}>
			{trend === 'up' ? '↑' : trend === 'down' ? '↓' : '→'}
			{trendValue}
		</div>
	</div>
</div>

<style>
	.kpi-card {
		display: flex;
		gap: 1rem;
		padding: 1.5rem;
		background: white;
		border-radius: 8px;
		box-shadow: 0 1px 3px rgba(0,0,0,0.1);
	}

	.kpi-value {
		font-size: 2rem;
		font-weight: bold;
	}

	.kpi-trend.up { color: #10b981; }
	.kpi-trend.down { color: #ef4444; }
</style>
```

@websocket_integration
```typescript
// src/lib/stores/websocket.ts
import { writable } from 'svelte/store';

interface WebSocketMessage {
	type: string;
	data: any;
}

function createWebSocketStore() {
	const { subscribe, set, update } = writable<WebSocket | null>(null);

	return {
		subscribe,
		connect: () => {
			const ws = new WebSocket('ws://localhost:8080/ws');

			ws.onmessage = (event) => {
				const message: WebSocketMessage = JSON.parse(event.data);
				// Handle different message types
				if (message.type === 'metric_update') {
					// Update metrics store
				}
			};

			ws.onopen = () => console.log('WebSocket connected');
			ws.onclose = () => console.log('WebSocket disconnected');

			set(ws);
		},
		disconnect: () => {
			update(ws => {
				ws?.close();
				return null;
			});
		}
	};
}

export const websocketStore = createWebSocketStore();
```

@backend_websocket
```go
// internal/presentation/http/handlers/websocket_handler.go
package handlers

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/websocket/v2"
)

type WebSocketHandler struct {
	clients map[*websocket.Conn]bool
}

func NewWebSocketHandler() *WebSocketHandler {
	return &WebSocketHandler{
		clients: make(map[*websocket.Conn]bool),
	}
}

func (h *WebSocketHandler) HandleWebSocket(c *websocket.Conn) {
	h.clients[c] = true
	defer func() {
		delete(h.clients, c)
		c.Close()
	}()

	for {
		// Read message
		_, msg, err := c.ReadMessage()
		if err != nil {
			break
		}

		// Process message and broadcast to all clients
		h.Broadcast(msg)
	}
}

func (h *WebSocketHandler) Broadcast(message []byte) {
	for client := range h.clients {
		client.WriteMessage(websocket.TextMessage, message)
	}
}
```

@rbac_middleware
```go
// internal/presentation/http/middleware/rbac.go
package middleware

import (
	"github.com/gofiber/fiber/v3"
)

func RequireRole(allowedRoles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Extract user role from JWT claims
		userRole := c.Locals("userRole").(string)

		// Check if user has required role
		for _, role := range allowedRoles {
			if userRole == role {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "Insufficient permissions",
		})
	}
}

// Usage: app.Get("/admin/users", middleware.RequireRole("admin"), handler)
```

@api_endpoints
```yaml
Dashboard:
  GET /api/v1/dashboard/overview:
    description: Get dashboard overview (KPIs, recent activity)
    authentication: Bearer token
    response: { kpis: [], recent_activity: [] }

  GET /api/v1/dashboard/metrics:
    description: Get metrics data for charts
    authentication: Bearer token
    query_params: { start_date, end_date, metric_type }
    response: { data: [], labels: [] }

Analytics:
  GET /api/v1/analytics/users:
    description: User analytics data
    authentication: Bearer token (admin only)
    response: { total_users, active_users, growth_rate }

  GET /api/v1/analytics/revenue:
    description: Revenue analytics
    authentication: Bearer token (admin only)
    response: { total_revenue, monthly_revenue: [] }

Reports:
  POST /api/v1/reports/generate:
    description: Generate report
    authentication: Bearer token
    body: { report_type, date_range, format }
    response: { report_id, download_url }

  GET /api/v1/reports:
    description: List generated reports
    authentication: Bearer token
    response: { reports: [] }

WebSocket:
  WS /ws:
    description: WebSocket connection for real-time updates
    authentication: JWT in query string
    messages:
      - type: metric_update
      - type: notification
      - type: activity
```

@readme_template
```markdown
# {{project_name}} Dashboard

Business intelligence dashboard with real-time data visualization.

## Features

- 📊 Interactive charts (Line, Bar, Pie)
- 📈 Real-time metrics updates
- 📋 Advanced data tables
- 🔔 Live notifications
- 📤 Export to CSV/PDF
- 👥 Role-based access control
- 🎨 Customizable widgets

## Quick Start

```bash
./scripts/dev.sh

# Dashboard: http://localhost:3000
# API: http://localhost:8080
```

## Default Users

- **Admin:** admin@example.com / admin123
- **User:** user@example.com / user123
- **Viewer:** viewer@example.com / viewer123

## Roles & Permissions

- **Admin:** Full access (manage users, view all data, generate reports)
- **User:** View dashboards, generate personal reports
- **Viewer:** Read-only access to dashboards

## Customization

1. Add new widgets in `frontend/src/lib/components/widgets/`
2. Add new charts in `frontend/src/lib/components/charts/`
3. Customize layout in `frontend/src/routes/(dashboard)/+layout.svelte`
4. Add new metrics in backend `internal/application/metrics_service.go`
```

@next_steps
1. Customize KPI cards for your metrics
2. Add domain-specific charts and data
3. Configure role-based permissions
4. Set up scheduled reports (if needed)
5. Integrate with your data sources
6. Deploy with `/deploy-setup`
