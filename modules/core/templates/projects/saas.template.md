# SaaS Application Template

@template_metadata
id: saas
name: SaaS Application
description: Multi-tenant SaaS platform with authentication, subscription billing, team management, and admin dashboard. Perfect for subscription-based software services.
complexity: advanced
estimated_setup_time: 12-15 minutes
recommended_for: Subscription-based software, team collaboration tools, business applications

@stack
backend:
  language: Go 1.25.4
  framework: Fiber v3.0.0-beta.3
  authentication: JWT with refresh tokens
  authorization: RBAC (Role-Based Access Control)
  multi_tenancy: Row-level security (tenant_id)

frontend:
  language: TypeScript
  framework: Svelte 5.17.3 + SvelteKit 2.17.3
  styling: Tailwind CSS v4.0.0-beta.8
  state: Svelte stores

database:
  engine: PostgreSQL 17.2
  orm: GORM v1.25.12
  multi_tenancy: Tenant isolation via tenant_id

additional:
  billing: Stripe Subscriptions
  email: Transactional emails (welcome, invites, billing)
  webhooks: Stripe webhook handling
  cache: Redis (session, rate limiting)

@features_included
- **Multi-Tenancy:**
  - Tenant (organization) management
  - Data isolation per tenant
  - Tenant switching
  - Subdomain per tenant (optional)

- **Authentication & Authorization:**
  - User registration/login
  - Email verification
  - Password reset
  - Social login (Google, GitHub)
  - JWT with refresh tokens
  - Role-based access control
  - Team member roles (Owner, Admin, Member, Viewer)

- **Subscription & Billing:**
  - Stripe subscription integration
  - Multiple pricing tiers (Free, Starter, Pro, Enterprise)
  - Usage-based billing (optional)
  - Trial period management
  - Payment method management
  - Invoice history
  - Subscription upgrades/downgrades
  - Webhook handling (subscription events)

- **Team Management:**
  - Invite team members
  - Member roles and permissions
  - Team member management
  - Pending invitations
  - Access control per resource

- **User Dashboard:**
  - Personal dashboard
  - Team overview
  - Usage statistics
  - Billing information
  - Account settings

- **Admin Panel:**
  - Tenant management
  - User management
  - Subscription overview
  - Revenue analytics
  - System health monitoring

@directory_structure
```
{{project_name}}/
├── backend/
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── tenant.go
│   │   │   ├── user.go
│   │   │   ├── subscription.go
│   │   │   ├── invitation.go
│   │   │   ├── role.go
│   │   │   └── permission.go
│   │   ├── application/
│   │   │   ├── auth_service.go
│   │   │   ├── tenant_service.go
│   │   │   ├── subscription_service.go
│   │   │   ├── invitation_service.go
│   │   │   └── billing_service.go
│   │   ├── infrastructure/
│   │   │   ├── billing/
│   │   │   │   └── stripe.go
│   │   │   ├── email/
│   │   │   │   └── mailer.go
│   │   │   └── cache/
│   │   │       └── redis.go
│   │   └── presentation/
│   │       └── http/
│   │           ├── handlers/
│   │           │   ├── auth_handler.go
│   │           │   ├── tenant_handler.go
│   │           │   ├── subscription_handler.go
│   │           │   ├── webhook_handler.go
│   │           │   └── user_handler.go
│   │           └── middleware/
│   │               ├── tenant.go          # Tenant context
│   │               ├── rbac.go            # Role checking
│   │               └── subscription.go    # Feature limits
│   └── ...
├── frontend/
│   ├── src/
│   │   ├── routes/
│   │   │   ├── (auth)/
│   │   │   │   ├── login/
│   │   │   │   ├── register/
│   │   │   │   ├── verify-email/
│   │   │   │   └── reset-password/
│   │   │   ├── (app)/
│   │   │   │   ├── +layout.svelte        # Tenant-aware layout
│   │   │   │   ├── dashboard/
│   │   │   │   │   └── +page.svelte
│   │   │   │   ├── team/
│   │   │   │   │   ├── +page.svelte
│   │   │   │   │   └── invite/
│   │   │   │   ├── billing/
│   │   │   │   │   ├── +page.svelte
│   │   │   │   │   ├── upgrade/
│   │   │   │   │   └── invoices/
│   │   │   │   └── settings/
│   │   │   │       ├── profile/
│   │   │   │       ├── organization/
│   │   │   │       └── security/
│   │   │   ├── (admin)/
│   │   │   │   ├── admin/
│   │   │   │   │   ├── tenants/
│   │   │   │   │   ├── users/
│   │   │   │   │   └── analytics/
│   │   │   └── pricing/
│   │   │       └── +page.svelte
│   │   └── lib/
│   │       ├── stores/
│   │       │   ├── auth.ts
│   │       │   ├── tenant.ts
│   │       │   └── subscription.ts
│   │       └── components/
│   │           ├── PricingCard.svelte
│   │           ├── UpgradeModal.svelte
│   │           └── InviteModal.svelte
└── ...
```

@database_schema
```sql
-- Tenants (Organizations)
CREATE TABLE tenants (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    subdomain VARCHAR(255) UNIQUE,
    plan VARCHAR(50) NOT NULL DEFAULT 'free',  -- free, starter, pro, enterprise
    stripe_customer_id VARCHAR(255),
    trial_ends_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Users (with tenant relationship)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    email_verified BOOLEAN DEFAULT false,
    email_verification_token VARCHAR(255),
    password_reset_token VARCHAR(255),
    password_reset_expires TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tenant Members (many-to-many with roles)
CREATE TABLE tenant_members (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) ON DELETE CASCADE,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(50) NOT NULL,  -- owner, admin, member, viewer
    invited_by INTEGER REFERENCES users(id),
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, user_id)
);

-- Invitations
CREATE TABLE invitations (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    invited_by INTEGER REFERENCES users(id),
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Subscriptions
CREATE TABLE subscriptions (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) ON DELETE CASCADE,
    stripe_subscription_id VARCHAR(255) UNIQUE,
    stripe_price_id VARCHAR(255),
    status VARCHAR(50) NOT NULL,  -- active, canceled, past_due, trialing
    current_period_start TIMESTAMP,
    current_period_end TIMESTAMP,
    cancel_at_period_end BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Usage Tracking (optional, for usage-based billing)
CREATE TABLE usage_records (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) ON DELETE CASCADE,
    metric VARCHAR(100) NOT NULL,  -- api_calls, storage_gb, seats, etc.
    quantity INTEGER NOT NULL,
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

@tenant_middleware
```go
// internal/presentation/http/middleware/tenant.go
package middleware

import (
	"github.com/gofiber/fiber/v3"
)

func TenantContext() fiber.Handler {
	return func(c fiber.Ctx) error {
		// Extract tenant from JWT claims or subdomain
		tenantID := c.Locals("tenantID").(uint)

		// Set tenant in context for all subsequent handlers
		c.Locals("tenant_id", tenantID)

		return c.Next()
	}
}

// Middleware to ensure all queries are scoped to current tenant
func EnforceTenantIsolation() fiber.Handler {
	return func(c fiber.Ctx) error {
		tenantID := c.Locals("tenant_id")

		if tenantID == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Tenant context required",
			})
		}

		return c.Next()
	}
}
```

@subscription_middleware
```go
// internal/presentation/http/middleware/subscription.go
package middleware

import (
	"github.com/gofiber/fiber/v3"
)

// RequireActivePlan ensures tenant has an active subscription
func RequireActivePlan(minPlan string) fiber.Handler {
	return func(c fiber.Ctx) error {
		tenant := c.Locals("tenant")  // Loaded by TenantContext middleware

		// Check if subscription is active
		if !tenant.HasActivePlan(minPlan) {
			return c.Status(fiber.StatusPaymentRequired).JSON(fiber.Map{
				"error": "Upgrade required",
				"required_plan": minPlan,
			})
		}

		return c.Next()
	}
}

// Usage: app.Get("/api/v1/advanced-feature", middleware.RequireActivePlan("pro"), handler)
```

@stripe_subscription_service
```go
// internal/infrastructure/billing/stripe.go
package billing

import (
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/customer"
	"github.com/stripe/stripe-go/v76/sub"
)

type StripeService struct {
	secretKey string
}

func NewStripeService(secretKey string) *StripeService {
	stripe.Key = secretKey
	return &StripeService{secretKey: secretKey}
}

func (s *StripeService) CreateCustomer(email string, name string) (*stripe.Customer, error) {
	params := &stripe.CustomerParams{
		Email: stripe.String(email),
		Name:  stripe.String(name),
	}
	return customer.New(params)
}

func (s *StripeService) CreateSubscription(customerID string, priceID string, trialDays int64) (*stripe.Subscription, error) {
	params := &stripe.SubscriptionParams{
		Customer: stripe.String(customerID),
		Items: []*stripe.SubscriptionItemsParams{
			{Price: stripe.String(priceID)},
		},
	}

	if trialDays > 0 {
		params.TrialPeriodDays = stripe.Int64(trialDays)
	}

	return sub.New(params)
}

func (s *StripeService) CancelSubscription(subscriptionID string) (*stripe.Subscription, error) {
	return sub.Cancel(subscriptionID, nil)
}

func (s *StripeService) UpdateSubscription(subscriptionID string, newPriceID string) (*stripe.Subscription, error) {
	// Get current subscription
	currentSub, err := sub.Get(subscriptionID, nil)
	if err != nil {
		return nil, err
	}

	// Update to new price
	params := &stripe.SubscriptionParams{
		Items: []*stripe.SubscriptionItemsParams{
			{
				ID:    stripe.String(currentSub.Items.Data[0].ID),
				Price: stripe.String(newPriceID),
			},
		},
	}

	return sub.Update(subscriptionID, params)
}
```

@pricing_tiers
```yaml
Plans:
  free:
    name: Free
    price: $0/month
    features:
      - 1 team member
      - 10 projects
      - Basic features
      - Community support
    limits:
      max_members: 1
      max_projects: 10
      api_calls_per_day: 100

  starter:
    name: Starter
    price: $29/month
    stripe_price_id: price_starter_monthly
    features:
      - 5 team members
      - 50 projects
      - All basic features
      - Email support
    limits:
      max_members: 5
      max_projects: 50
      api_calls_per_day: 1000

  pro:
    name: Pro
    price: $99/month
    stripe_price_id: price_pro_monthly
    features:
      - 20 team members
      - Unlimited projects
      - All advanced features
      - Priority support
      - Custom integrations
    limits:
      max_members: 20
      max_projects: -1  # unlimited
      api_calls_per_day: 10000

  enterprise:
    name: Enterprise
    price: Custom
    features:
      - Unlimited team members
      - Unlimited projects
      - All features
      - Dedicated support
      - SLA guarantee
      - Custom deployment
    limits:
      max_members: -1   # unlimited
      max_projects: -1  # unlimited
      api_calls_per_day: -1  # unlimited
```

@tenant_store_example
```typescript
// src/lib/stores/tenant.ts
import { writable, derived } from 'svelte/store';
import { apiRequest } from '$lib/api/client';

interface Tenant {
	id: number;
	name: string;
	slug: string;
	plan: 'free' | 'starter' | 'pro' | 'enterprise';
	subscription: {
		status: string;
		current_period_end: string;
		cancel_at_period_end: boolean;
	};
	limits: {
		max_members: number;
		max_projects: number;
		api_calls_per_day: number;
	};
	usage: {
		members: number;
		projects: number;
		api_calls_today: number;
	};
}

function createTenantStore() {
	const { subscribe, set } = writable<Tenant | null>(null);

	return {
		subscribe,
		load: async () => {
			const tenant = await apiRequest<Tenant>('/tenant/current');
			set(tenant);
		},
		switch: async (tenantId: number) => {
			const tenant = await apiRequest<Tenant>(`/tenant/${tenantId}/switch`, {
				method: 'POST'
			});
			set(tenant);
		}
	};
}

export const tenant = createTenantStore();

// Derived stores for feature flags
export const canInviteMembers = derived(tenant, ($tenant) => {
	if (!$tenant) return false;
	const limit = $tenant.limits.max_members;
	return limit === -1 || $tenant.usage.members < limit;
});

export const canCreateProject = derived(tenant, ($tenant) => {
	if (!$tenant) return false;
	const limit = $tenant.limits.max_projects;
	return limit === -1 || $tenant.usage.projects < limit;
});
```

@webhook_handler
```go
// internal/presentation/http/handlers/webhook_handler.go
package handlers

import (
	"io"
	"github.com/gofiber/fiber/v3"
	"github.com/stripe/stripe-go/v76/webhook"
)

type WebhookHandler struct {
	webhookSecret string
}

func (h *WebhookHandler) HandleStripeWebhook(c fiber.Ctx) error {
	payload := c.Body()
	sig := c.Get("Stripe-Signature")

	event, err := webhook.ConstructEvent(payload, sig, h.webhookSecret)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Handle different event types
	switch event.Type {
	case "customer.subscription.created":
		// Handle new subscription
	case "customer.subscription.updated":
		// Handle subscription update (upgrade/downgrade)
	case "customer.subscription.deleted":
		// Handle subscription cancellation
	case "invoice.payment_succeeded":
		// Handle successful payment
	case "invoice.payment_failed":
		// Handle failed payment (send notification, suspend account, etc.)
	}

	return c.JSON(fiber.Map{"received": true})
}
```

@api_endpoints
```yaml
Authentication:
  POST /api/v1/auth/register:
    body: { email, password, tenant_name }
    response: { user, tenant, token }

  POST /api/v1/auth/login:
    body: { email, password }
    response: { user, tenants: [], token }

Tenants:
  GET /api/v1/tenant/current:
    authentication: Bearer token
    response: { tenant, subscription, limits, usage }

  POST /api/v1/tenant/{id}/switch:
    authentication: Bearer token
    description: Switch to different tenant (if user is member)
    response: { tenant, token }

  GET /api/v1/tenant/members:
    authentication: Bearer token
    response: { members: [] }

  POST /api/v1/tenant/members/invite:
    authentication: Bearer token (admin+ role)
    body: { email, role }
    response: { invitation }

  DELETE /api/v1/tenant/members/{id}:
    authentication: Bearer token (admin+ role)
    response: { message }

Subscriptions:
  GET /api/v1/subscription:
    authentication: Bearer token
    response: { subscription, upcoming_invoice }

  POST /api/v1/subscription/create:
    authentication: Bearer token (owner role)
    body: { price_id }
    response: { subscription }

  POST /api/v1/subscription/upgrade:
    authentication: Bearer token (owner role)
    body: { new_price_id }
    response: { subscription }

  POST /api/v1/subscription/cancel:
    authentication: Bearer token (owner role)
    response: { subscription }

  POST /api/v1/subscription/portal:
    authentication: Bearer token (owner role)
    description: Create Stripe billing portal session
    response: { url }

Webhooks:
  POST /webhooks/stripe:
    authentication: Stripe signature
    description: Handle Stripe events
    response: { received: true }
```

@readme_template
```markdown
# {{project_name}} SaaS

Multi-tenant SaaS platform with subscription billing and team management.

## Features

- 🏢 Multi-tenancy (organization support)
- 💳 Stripe subscription billing
- 👥 Team management with roles
- 🎯 Role-based access control
- 📊 Usage tracking and limits
- 📧 Team invitations
- 🔒 Enterprise-grade security

## Quick Start

```bash
# Configure Stripe
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...

./scripts/dev.sh

# App: http://localhost:3000
# Admin: http://localhost:3000/admin
```

## Pricing Plans

- **Free:** $0/month - 1 member, 10 projects
- **Starter:** $29/month - 5 members, 50 projects
- **Pro:** $99/month - 20 members, unlimited projects
- **Enterprise:** Custom pricing - unlimited everything

## Stripe Webhooks

Configure webhook endpoint in Stripe Dashboard:
```
https://yourapp.com/webhooks/stripe
```

Events to listen for:
- customer.subscription.created
- customer.subscription.updated
- customer.subscription.deleted
- invoice.payment_succeeded
- invoice.payment_failed

## Roles & Permissions

- **Owner:** Full control (billing, delete tenant)
- **Admin:** Manage members, settings
- **Member:** Use all features
- **Viewer:** Read-only access
```

@next_steps
1. Configure Stripe products and prices
2. Set up Stripe webhook endpoint
3. Customize pricing plans and limits
4. Configure email templates (invitations, billing)
5. Test subscription flow (free trial → paid)
6. Test team invitations
7. Test role-based permissions
8. Deploy with `/deploy-setup`
