/**
 * Guarani Markets — Edge Cache Worker
 * Cloudflare Workers · v1.0.0
 *
 * Capa edge/cache para reducir carga del backend financiero.
 * Cachea: homepage, leaderboard, market summaries, trending, featured.
 * NO cachea: apuestas, balances, operaciones críticas.
 */

import { CacheManager } from './cache';
import { Router } from './router';
import { PayloadOptimizer } from './optimizer';
import { MetricsCollector } from './metrics';

export default {
  async fetch(request, env, ctx) {
    const metrics = new MetricsCollector(env);
    const router = new Router(env);
    const cache = new CacheManager(env, ctx);
    const optimizer = new PayloadOptimizer();

    const url = new URL(request.url);
    const startTime = Date.now();

    try {
      // ── 1. Detectar rutas que NUNCA se cachean ─────────────────────────────
      if (router.isNonCacheable(url.pathname)) {
        metrics.record('bypass', url.pathname);
        return await fetchOrigin(request, env, { cached: false });
      }

      // ── 2. Solo GET/HEAD son cacheables ────────────────────────────────────
      if (!['GET', 'HEAD'].includes(request.method)) {
        return await fetchOrigin(request, env, { cached: false });
      }

      // ── 3. Intentar servir desde cache ────────────────────────────────────
      const cacheKey = cache.buildKey(request, url);
      const cachedResponse = await cache.get(cacheKey, url.pathname);

      if (cachedResponse) {
        const elapsed = Date.now() - startTime;
        metrics.record('hit', url.pathname, elapsed);

        return optimizer.addHeaders(cachedResponse, {
          'X-Cache': 'HIT',
          'X-Cache-Age': cachedResponse.headers.get('Age') || '0',
          'X-Edge-Latency': `${elapsed}ms`,
          'X-Worker-Version': '1.0.0',
        });
      }

      // ── 4. Cache MISS → fetch al origen ───────────────────────────────────
      const originResponse = await fetchOrigin(request, env, { cached: true });

      if (!originResponse.ok) {
        metrics.record('error', url.pathname);
        return originResponse;
      }

      // ── 5. Optimizar payload antes de cachear ─────────────────────────────
      const optimized = await optimizer.compress(originResponse, request);

      // ── 6. Determinar TTL y almacenar en cache ────────────────────────────
      const ttl = router.getTTL(url.pathname);
      const responseToCache = optimizer.addHeaders(optimized, {
        'Cache-Control': `public, max-age=${ttl}, stale-while-revalidate=${ttl * 2}`,
        'X-Cache': 'MISS',
        'X-Cache-TTL': `${ttl}`,
        'X-Edge-Latency': `${Date.now() - startTime}ms`,
        'X-Worker-Version': '1.0.0',
        'Vary': 'Accept-Encoding, Accept',
      });

      // Guardar en background (no bloquea la respuesta)
      ctx.waitUntil(cache.put(cacheKey, responseToCache.clone(), ttl, url.pathname));

      const elapsed = Date.now() - startTime;
      metrics.record('miss', url.pathname, elapsed);

      return responseToCache;

    } catch (err) {
      console.error('[Worker] Error:', err.message);
      // Fallback transparente al origen
      return await fetchOrigin(request, env, { cached: false });
    }
  },

  // ── Scheduled handler para invalidación periódica ──────────────────────────
  async scheduled(event, env, ctx) {
    const cache = new CacheManager(env, ctx);

    switch (event.cron) {
      // Cada 5 min: invalidar leaderboard y trending
      case '*/5 * * * *':
        await cache.invalidatePattern(['/api/leaderboard', '/api/markets/trending', '/leaderboard', '/markets/trending']);
        break;

      // Cada 15 min: invalidar market summaries
      case '*/15 * * * *':
        await cache.invalidatePattern(['/api/markets/summary', '/api/markets/featured', '/markets/featured']);
        break;

      // Cada hora: invalidar homepage
      case '0 * * * *':
        await cache.invalidatePattern(['/', '/home', 'homepage']);
        break;
    }
  },
};

// ── Helper: fetch al backend origen ───────────────────────────────────────────
async function fetchOrigin(request, env, options = {}) {
  const originUrl = new URL(request.url);
  originUrl.hostname = env.ORIGIN_HOSTNAME;

  const originRequest = new Request(originUrl.toString(), {
    method: request.method,
    headers: addOriginHeaders(request.headers, env),
    body: request.method !== 'GET' && request.method !== 'HEAD' ? request.body : undefined,
  });

  const response = await fetch(originRequest);

  // Clonar con headers adicionales
  const newHeaders = new Headers(response.headers);
  newHeaders.set('X-Served-By', 'guarani-edge');
  newHeaders.set('X-Origin-Status', response.status.toString());
  if (!options.cached) {
    newHeaders.set('Cache-Control', 'no-store, private');
  }

  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers: newHeaders,
  });
}

function addOriginHeaders(headers, env) {
  const newHeaders = new Headers(headers);
  newHeaders.set('X-Forwarded-By', 'guarani-edge-worker');
  newHeaders.set('X-Worker-Token', env.WORKER_SECRET_TOKEN);
  // Remover headers que no deben llegar al origen
  newHeaders.delete('Cookie'); // cookies manejadas por origen directamente
  return newHeaders;
}
