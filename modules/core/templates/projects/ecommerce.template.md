# E-Commerce Store Template

@template_metadata
id: ecommerce
name: E-Commerce Store
description: Full-featured online store with product catalog, shopping cart, checkout, and payment processing. Ready for Stripe integration.
complexity: advanced
estimated_setup_time: 10-12 minutes
recommended_for: Online shops, marketplaces, product catalogs

@stack
backend:
  language: Go 1.25.4
  framework: Fiber v3.0.0-beta.3
  payments: Stripe SDK
  email: SMTP for order confirmations

frontend:
  language: TypeScript
  framework: Svelte 5.17.3 + SvelteKit 2.17.3
  styling: Tailwind CSS v4.0.0-beta.8
  cart: Svelte stores

database:
  engine: PostgreSQL 17.2
  orm: GORM v1.25.12
  file_storage: Local or S3-compatible (product images)

additional:
  payments: Stripe (cards, Apple Pay, Google Pay)
  shipping: Shipping calculator
  tax: Tax calculation
  inventory: Stock management

@features_included
- **Product Management:**
  - Product catalog with categories
  - Product variants (size, color, etc.)
  - Product images (multiple per product)
  - Stock tracking
  - Product search and filtering
  - Related products

- **Shopping Cart:**
  - Add/remove/update items
  - Persistent cart (database-backed)
  - Cart totals with tax and shipping
  - Promo code support
  - Save for later

- **Checkout:**
  - Multi-step checkout
  - Guest checkout option
  - Address management
  - Shipping options
  - Payment processing (Stripe)
  - Order confirmation emails

- **User Accounts:**
  - Customer registration/login
  - Order history
  - Wishlist
  - Saved addresses
  - Account settings

- **Admin Panel:**
  - Product CRUD
  - Order management
  - Customer management
  - Sales analytics
  - Inventory reports

@directory_structure
```
{{project_name}}/
├── backend/
│   ├── internal/
│   │   ├── domain/
│   │   │   ├── product.go
│   │   │   ├── category.go
│   │   │   ├── cart.go
│   │   │   ├── order.go
│   │   │   ├── payment.go
│   │   │   └── customer.go
│   │   ├── application/
│   │   │   ├── product_service.go
│   │   │   ├── cart_service.go
│   │   │   ├── order_service.go
│   │   │   ├── payment_service.go
│   │   │   └── shipping_service.go
│   │   └── infrastructure/
│   │       ├── payment/
│   │       │   └── stripe.go
│   │       ├── email/
│   │       │   └── smtp.go
│   │       └── storage/
│   │           └── s3.go
│   └── ...
├── frontend/
│   ├── src/
│   │   ├── routes/
│   │   │   ├── +page.svelte                # Homepage
│   │   │   ├── products/
│   │   │   │   ├── +page.svelte            # Product list
│   │   │   │   ├── [id]/
│   │   │   │   │   └── +page.svelte        # Product detail
│   │   │   │   └── category/
│   │   │   │       └── [slug]/
│   │   │   │           └── +page.svelte
│   │   │   ├── cart/
│   │   │   │   └── +page.svelte
│   │   │   ├── checkout/
│   │   │   │   ├── +page.svelte            # Multi-step checkout
│   │   │   │   ├── shipping/
│   │   │   │   ├── payment/
│   │   │   │   └── confirmation/
│   │   │   ├── account/
│   │   │   │   ├── +page.svelte
│   │   │   │   ├── orders/
│   │   │   │   ├── addresses/
│   │   │   │   └── wishlist/
│   │   │   └── admin/
│   │   │       ├── products/
│   │   │       ├── orders/
│   │   │       └── customers/
│   │   └── lib/
│   │       ├── components/
│   │       │   ├── ProductCard.svelte
│   │       │   ├── CartItem.svelte
│   │       │   ├── CheckoutForm.svelte
│   │       │   └── PaymentForm.svelte
│   │       └── stores/
│   │           ├── cart.ts
│   │           └── checkout.ts
└── ...
```

@database_schema
```sql
-- Products
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    parent_id INTEGER REFERENCES categories(id)
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL,
    compare_at_price DECIMAL(10, 2),
    category_id INTEGER REFERENCES categories(id),
    stock_quantity INTEGER DEFAULT 0,
    sku VARCHAR(100) UNIQUE,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE product_images (
    id SERIAL PRIMARY KEY,
    product_id INTEGER REFERENCES products(id) ON DELETE CASCADE,
    url VARCHAR(500) NOT NULL,
    is_primary BOOLEAN DEFAULT false,
    display_order INTEGER DEFAULT 0
);

CREATE TABLE product_variants (
    id SERIAL PRIMARY KEY,
    product_id INTEGER REFERENCES products(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,  -- e.g., "Size: Large, Color: Red"
    price_adjustment DECIMAL(10, 2) DEFAULT 0,
    sku VARCHAR(100) UNIQUE,
    stock_quantity INTEGER DEFAULT 0
);

-- Cart & Orders
CREATE TABLE carts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
    session_id VARCHAR(255),  -- For guest carts
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cart_items (
    id SERIAL PRIMARY KEY,
    cart_id INTEGER REFERENCES carts(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id),
    variant_id INTEGER REFERENCES product_variants(id),
    quantity INTEGER NOT NULL,
    price DECIMAL(10, 2) NOT NULL  -- Price at time of adding
);

CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    order_number VARCHAR(50) UNIQUE NOT NULL,
    user_id INTEGER REFERENCES users(id),
    status VARCHAR(50) NOT NULL,  -- pending, processing, shipped, delivered, cancelled
    subtotal DECIMAL(10, 2) NOT NULL,
    tax DECIMAL(10, 2) DEFAULT 0,
    shipping DECIMAL(10, 2) DEFAULT 0,
    total DECIMAL(10, 2) NOT NULL,
    shipping_address JSONB,
    billing_address JSONB,
    payment_method VARCHAR(50),
    payment_status VARCHAR(50),  -- pending, paid, failed, refunded
    stripe_payment_intent_id VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
    product_id INTEGER REFERENCES products(id),
    variant_id INTEGER REFERENCES product_variants(id),
    quantity INTEGER NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    name VARCHAR(255),  -- Snapshot at time of order
    sku VARCHAR(100)
);
```

@cart_store_example
```typescript
// src/lib/stores/cart.ts
import { writable, derived } from 'svelte/store';
import { apiRequest } from '$lib/api/client';

interface CartItem {
	id: number;
	product_id: number;
	variant_id?: number;
	quantity: number;
	price: number;
	product: {
		name: string;
		image_url: string;
		slug: string;
	};
}

function createCartStore() {
	const { subscribe, set, update } = writable<CartItem[]>([]);

	return {
		subscribe,
		load: async () => {
			const cart = await apiRequest<{items: CartItem[]}>('/cart');
			set(cart.items);
		},
		add: async (productId: number, quantity: number = 1, variantId?: number) => {
			const item = await apiRequest<CartItem>('/cart/items', {
				method: 'POST',
				body: JSON.stringify({ product_id: productId, quantity, variant_id: variantId })
			});
			update(items => [...items, item]);
		},
		update: async (itemId: number, quantity: number) => {
			await apiRequest(`/cart/items/${itemId}`, {
				method: 'PUT',
				body: JSON.stringify({ quantity })
			});
			update(items => items.map(i => i.id === itemId ? {...i, quantity} : i));
		},
		remove: async (itemId: number) => {
			await apiRequest(`/cart/items/${itemId}`, { method: 'DELETE' });
			update(items => items.filter(i => i.id !== itemId));
		},
		clear: async () => {
			await apiRequest('/cart', { method: 'DELETE' });
			set([]);
		}
	};
}

export const cart = createCartStore();

// Derived store for cart totals
export const cartTotals = derived(cart, ($cart) => {
	const subtotal = $cart.reduce((sum, item) => sum + (item.price * item.quantity), 0);
	const tax = subtotal * 0.1;  // Example: 10% tax
	const shipping = subtotal > 50 ? 0 : 5.99;  // Free shipping over $50
	const total = subtotal + tax + shipping;

	return { subtotal, tax, shipping, total };
});
```

@stripe_integration
```go
// internal/infrastructure/payment/stripe.go
package payment

import (
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
)

type StripePayment struct {
	secretKey string
}

func NewStripePayment(secretKey string) *StripePayment {
	stripe.Key = secretKey
	return &StripePayment{secretKey: secretKey}
}

func (s *StripePayment) CreatePaymentIntent(amount int64, currency string) (*stripe.PaymentIntent, error) {
	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amount), // Amount in cents
		Currency: stripe.String(currency),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}

	return paymentintent.New(params)
}

func (s *StripePayment) ConfirmPayment(paymentIntentID string) (*stripe.PaymentIntent, error) {
	return paymentintent.Get(paymentIntentID, nil)
}
```

@payment_form_example
```svelte
<!-- src/lib/components/PaymentForm.svelte -->
<script lang="ts">
	import { loadStripe } from '@stripe/stripe-js';
	import { Elements, PaymentElement } from 'svelte-stripe';

	export let clientSecret: string;
	export let amount: number;

	let stripe = loadStripe('pk_test_...');
	let processing = false;

	async function handleSubmit() {
		processing = true;
		// Payment processing logic
	}
</script>

<form on:submit|preventDefault={handleSubmit}>
	<Elements {stripe} {clientSecret}>
		<PaymentElement />
	</Elements>

	<div class="order-total">
		<strong>Total: ${(amount / 100).toFixed(2)}</strong>
	</div>

	<button type="submit" disabled={processing}>
		{processing ? 'Processing...' : 'Pay Now'}
	</button>
</form>
```

@api_endpoints
```yaml
Products:
  GET /api/v1/products:
    query_params: { page, category, search, sort }
    response: { products: [], total, page }

  GET /api/v1/products/:id:
    response: { product, images, variants, related_products }

Cart:
  GET /api/v1/cart:
    authentication: optional (user or session)
    response: { items: [], totals }

  POST /api/v1/cart/items:
    body: { product_id, quantity, variant_id }
    response: { item }

  PUT /api/v1/cart/items/:id:
    body: { quantity }
    response: { item }

  DELETE /api/v1/cart/items/:id:
    response: { message }

Checkout:
  POST /api/v1/checkout/create-intent:
    authentication: required
    body: { cart_id, shipping_address, billing_address }
    response: { payment_intent_id, client_secret }

  POST /api/v1/checkout/confirm:
    body: { payment_intent_id }
    response: { order }

Orders:
  GET /api/v1/orders:
    authentication: required
    response: { orders: [] }

  GET /api/v1/orders/:id:
    authentication: required
    response: { order, items }
```

@readme_template
```markdown
# {{project_name}} Store

Full-featured e-commerce platform with Stripe payment processing.

## Features

- 🛍️ Product catalog with categories
- 🛒 Shopping cart (persistent)
- 💳 Stripe payment processing
- 📦 Order management
- 👤 Customer accounts
- 📊 Admin panel
- 📧 Order confirmation emails

## Quick Start

```bash
# Set up Stripe keys in .env
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...

./scripts/dev.sh

# Store: http://localhost:3000
# Admin: http://localhost:3000/admin
```

## Test Cards (Stripe)

- **Success:** 4242 4242 4242 4242
- **Decline:** 4000 0000 0000 0002
- Any future expiration date, any CVC

## Admin Access

Default admin: admin@example.com / admin123

## Customization

1. Add products via admin panel
2. Configure shipping rates
3. Set up tax rules
4. Customize email templates
5. Update product categories
```

@next_steps
1. Configure Stripe keys (test mode)
2. Add products via admin panel
3. Customize product categories
4. Configure shipping options
5. Set up email templates
6. Test checkout flow
7. Switch to Stripe production keys
8. Deploy with `/deploy-setup`
