# Guarani Markets Frontend

A high-performance, modern, and premium frontend for the Guarani Markets prediction platform.

## Architecture & Tech Stack

- **Framework**: SvelteKit
- **Language**: TypeScript
- **Styling**: TailwindCSS V4
- **Edge Deployment**: Cloudflare Pages adapter configured natively.
- **PWA**: Native support via `manifest.json` and a caching service worker (`sw.js`).
- **Data Fetching**: Optimized polling without websockets (10s on homepage, 5s on market details).

## Features

- ⚡ **Ultra-fast**: Edge-optimized via Cloudflare. Minimal JS payload.
- 🎨 **Premium UX/UI**: Dark-themed, Fintech-oriented design (inspired by Stripe, Polymarket). 
- 📱 **Mobile-First**: Fully responsive with native app feel (installable PWA).
- 🧩 **Components**: Reusable, highly optimized UI components.

## Local Development

```bash
# Install dependencies
npm install

# Start development server
npm run dev

# Build for production
npm run build
```

## Cloudflare Pages Deployment

This project uses `@sveltejs/adapter-cloudflare` specifically tuned for `cfTarget: pages`.

### Automated Deployment

1. Connect your GitHub repository to Cloudflare Pages.
2. Set the build framework to **SvelteKit**.
3. Build command: `npm run build`
4. Build output directory: `.svelte-kit/cloudflare`
5. Root directory: `/` (or your subdirectory).

### Edge Optimization

The platform is designed to run efficiently at the edge. SvelteKit SSR processes HTML near the user, and static assets are cached agressively.

The Custom Service Worker caches all static assets for instant loading upon returning visits.
