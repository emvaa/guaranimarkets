/**
 * Invalidation Worker — Guarani Markets
 *
 * Worker separado que expone una API interna para forzar
 * invalidación de cache desde el backend financiero.
 *
 * Endpoint: POST /purge
 * Auth: Bearer token (PURGE_SECRET_TOKEN)
 *
 * Body JSON:
 *   { "urls": ["https://guaranimarkets.com/api/markets/trending"] }
 *   { "tags": ["leaderboard", "markets"] }
 *   { "pattern": "markets/summary" }
 */

import { CacheManager } from './cache';

export default {
  async fetch(request, env, ctx) {
    // Solo POST
    if (request.method !== 'POST') {
      return new Response('Method Not Allowed', { status: 405 });
    }

    // Validar ruta
    const url = new URL(request.url);
    if (url.pathname !== '/purge') {
      return new Response('Not Found', { status: 404 });
    }

    // Autenticación
    const auth = request.headers.get('Authorization');
    const token = auth?.replace('Bearer ', '');

    if (!token || token !== env.PURGE_SECRET_TOKEN) {
      return new Response('Unauthorized', { status: 401 });
    }

    // Parsear body
    let body;
    try {
      body = await request.json();
    } catch {
      return new Response('Invalid JSON', { status: 400 });
    }

    const cache = new CacheManager(env, ctx);
    const results = [];

    // Purge por URLs
    if (body.urls && Array.isArray(body.urls)) {
      for (const url of body.urls) {
        await cache.purge(url);
        results.push({ type: 'url', target: url, status: 'purged' });
      }
    }

    // Purge por tags
    if (body.tags && Array.isArray(body.tags)) {
      for (const tag of body.tags) {
        await cache.invalidateByTag(tag);
        results.push({ type: 'tag', target: tag, status: 'purged' });
      }
    }

    // Purge por pattern
    if (body.pattern) {
      await cache.invalidatePattern([body.pattern]);
      results.push({ type: 'pattern', target: body.pattern, status: 'purged' });
    }

    return new Response(JSON.stringify({ success: true, results }), {
      headers: { 'Content-Type': 'application/json' },
    });
  },
};
