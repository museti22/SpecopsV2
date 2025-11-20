# Landing Page Template

@template_metadata
id: landing-page
name: Static Landing Page
description: Beautiful, fast, SEO-optimized landing page built with Svelte and SvelteKit. Perfect for marketing sites, portfolios, and company websites.
complexity: beginner
estimated_setup_time: 3-5 minutes
recommended_for: Marketing sites, portfolios, product pages, company websites

@stack
frontend:
  language: TypeScript
  framework: Svelte 5.17.3 + SvelteKit 2.17.3 (SSG mode)
  styling: Tailwind CSS v4.0.0-beta.8
  build_tool: Vite 6.0.7

additional:
  ssg: Static Site Generation
  hosting: Vercel, Netlify, or static hosting
  seo: Optimized meta tags, sitemap, robots.txt
  performance: Lazy loading, image optimization

@features_included
- Static site generation (SSG)
- SEO optimized (meta tags, Open Graph, Twitter Cards)
- Responsive design (mobile-first)
- Smooth animations
- Contact form (with form service integration ready)
- Google Analytics ready
- Sitemap generation
- Fast page loads (< 1s)
- Perfect Lighthouse scores

@directory_structure
```
{{project_name}}/
├── src/
│   ├── routes/
│   │   ├── +layout.svelte
│   │   ├── +page.svelte              # Homepage
│   │   ├── about/
│   │   │   └── +page.svelte
│   │   ├── services/
│   │   │   └── +page.svelte
│   │   ├── contact/
│   │   │   └── +page.svelte
│   │   └── blog/
│   │       ├── +page.svelte
│   │       └── [slug]/
│   │           └── +page.svelte
│   ├── lib/
│   │   ├── components/
│   │   │   ├── Hero.svelte
│   │   │   ├── Features.svelte
│   │   │   ├── CTA.svelte
│   │   │   ├── Footer.svelte
│   │   │   └── Navigation.svelte
│   │   └── data/
│   │       └── content.ts
│   └── app.html
├── static/
│   ├── images/
│   ├── favicon.png
│   ├── robots.txt
│   └── sitemap.xml
├── svelte.config.js
├── tailwind.config.js
├── package.json
└── README.md
```

@pages_included
- **Homepage (/)** - Hero section, features, CTA
- **About (/about)** - Company/personal info
- **Services (/services)** - Services or offerings
- **Contact (/contact)** - Contact form
- **Blog (/blog)** - Optional blog (markdown-based)

@homepage_example
```svelte
<script lang="ts">
	import Hero from '$lib/components/Hero.svelte';
	import Features from '$lib/components/Features.svelte';
	import CTA from '$lib/components/CTA.svelte';
</script>

<svelte:head>
	<title>{{project_name}} - Tagline Here</title>
	<meta name="description" content="Your compelling description here" />
</svelte:head>

<Hero
	title="Welcome to {{project_name}}"
	subtitle="Your tagline or value proposition goes here"
	ctaText="Get Started"
	ctaLink="/contact"
/>

<Features
	features={[
		{ icon: '🚀', title: 'Fast', description: 'Lightning-fast page loads' },
		{ icon: '📱', title: 'Responsive', description: 'Works on all devices' },
		{ icon: '🎨', title: 'Beautiful', description: 'Modern, clean design' }
	]}
/>

<CTA
	title="Ready to get started?"
	subtitle="Contact us today for a free consultation"
	buttonText="Contact Us"
	buttonLink="/contact"
/>
```

@seo_config
```typescript
// src/lib/config/seo.ts
export const seoConfig = {
	siteName: '{{project_name}}',
	siteUrl: 'https://yoursite.com',
	description: 'Your site description here',
	author: 'Your Name',
	ogImage: '/images/og-image.jpg',
	twitterHandle: '@yourhandle'
};
```

@deployment_options
**Vercel (Recommended):**
```bash
npm install -g vercel
vercel
```

**Netlify:**
```bash
npm run build
# Drag & drop 'build' folder to Netlify
```

**Static Hosting:**
```bash
npm run build
# Upload 'build' folder to any static host
```

@customization_guide
1. **Update content:**
   - Edit `src/lib/data/content.ts`
   - Modify page components in `src/routes/`

2. **Change colors:**
   - Edit `tailwind.config.js`
   - Update CSS variables in `app.css`

3. **Add pages:**
   - Create new folder in `src/routes/`
   - Add `+page.svelte` file

4. **Add blog posts:**
   - Create markdown files in `src/routes/blog/posts/`
   - Or use a CMS like Sanity/Contentful

@performance_optimizations
- Image lazy loading
- Code splitting
- Minimal JavaScript
- Prerendered at build time
- Optimized fonts
- Compressed assets

@readme_template
```markdown
# {{project_name}}

A modern, fast, SEO-optimized landing page.

## Quick Start

```bash
npm install
npm run dev
```

Visit: http://localhost:5173

## Build for Production

```bash
npm run build
npm run preview  # Preview production build
```

## Deploy

### Vercel (recommended)
```bash
vercel
```

### Netlify
```bash
npm run build
# Upload 'build' folder
```

## Customize

1. Edit content in `src/lib/data/content.ts`
2. Modify pages in `src/routes/`
3. Update colors in `tailwind.config.js`
4. Replace images in `static/images/`

## Performance

- ⚡ Static Site Generation (SSG)
- 📦 Minimal JavaScript
- 🎨 Tailwind CSS (purged in production)
- 🖼️ Optimized images
- 🚀 Perfect Lighthouse scores

## SEO

- ✅ Meta tags
- ✅ Open Graph tags
- ✅ Twitter Cards
- ✅ Sitemap
- ✅ Robots.txt

---

Built with Svelte + SvelteKit + Tailwind CSS
```

@next_steps
1. Customize content in `src/lib/data/content.ts`
2. Replace placeholder images
3. Update SEO metadata
4. Add Google Analytics (if needed)
5. Deploy to Vercel/Netlify
6. Point custom domain
