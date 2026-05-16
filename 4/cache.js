/**
 * CacheManager — Guarani Markets Edge Worker
 *
 * Dos capas de cache:
 *   1. Cache API de Cloudflare Workers (más rápido, L1)
 *   2. Cloudflare KV como fallback (L2, cross-region)
 *
 * Invalidación por:
 *   - Tags (group invalidation)
 *   - Pattern matching en KV keys
 *   - Hard purge por URL exacta
 */

import { Router } from './router';

// Prefijos de namespace en KV
const KV_PREFIX = 'gm:cache:';
const KV_META_PREFIX = 'gm:meta:';
const KV_TAGS_PREFIX = 'gm:tags:';

export class CacheManager {
  constructor(env, ctx) {
    this.env = env;
    this.ctx = ctx;
    this.router = new Router(env);
    this.useKV = !!env.CACHE_KV; // KV es opcional
    this.cacheAPI = caches.default;
    this.defaultTTL = parseInt(env.DEFAULT_TTL || '60');
  }

  // ── Construcción de cache key ──────────────────────────────────────────────

  /**
   * Genera una cache key normalizada.
   * Incluye: pathname + query params relevantes + Accept-Encoding.
   */
  buildKey(request, url) {
    // Normalizar query params (ordenar para evitar duplicados)
    const sortedParams = new URLSearchParams(
      [...url.searchParams.entries()].sort(([a], [b]) => a.localeCompare(b))
    );

    // Remover params que no deben afectar la cache (tracking, analytics)
    const IGNORED_PARAMS = ['utm_source', 'utm_medium', 'utm_campaign', 'fbclid', '_ga', 'ref'];
    IGNORED_PARAMS.forEach((p) => sortedParams.delete(p));

    const normalizedUrl = new URL(url.toString());
    normalizedUrl.search = sortedParams.toString();

    // La Cache API usa Request objects como key
    return new Request(normalizedUrl.toString(), {
      method: 'GET',
      headers: {
        'Accept-Encoding': request.headers.get('Accept-Encoding') || 'gzip',
      },
    });
  }

  /**
   * Genera la KV key (string) desde una URL.
   */
  buildKVKey(url) {
    const u = typeof url === 'string' ? new URL(url) : url;
    const sortedParams = new URLSearchParams(
      [...u.searchParams.entries()].sort(([a], [b]) => a.localeCompare(b))
    );
    return `${KV_PREFIX}${u.pathname}?${sortedParams.toString()}`;
  }

  // ── Lectura de cache ───────────────────────────────────────────────────────

  async get(cacheKey, pathname) {
    // L1: Cache API (sub-ms latency)
    try {
      const cached = await this.cacheAPI.match(cacheKey);
      if (cached) {
        // Verificar que no está marcado como invalidado en KV
        if (this.useKV && await this._isInvalidated(pathname)) {
          await this.cacheAPI.delete(cacheKey);
          return null;
        }
        return cached;
      }
    } catch (err) {
      console.warn('[Cache] L1 miss error:', err.message);
    }

    // L2: KV (fallback cross-region, ~10ms)
    if (this.useKV) {
      return await this._getFromKV(cacheKey);
    }

    return null;
  }

  // ── Escritura de cache ────────────────────────────────────────────────────

  async put(cacheKey, response, ttl, pathname) {
    const tags = this.router.getCacheTags(pathname);

    // L1: Cache API
    try {
      // La Cache API respeta Cache-Control del response
      await this.cacheAPI.put(cacheKey, response.clone());
    } catch (err) {
      console.error('[Cache] L1 put error:', err.message);
    }

    // L2: KV (con metadata de tags para invalidación)
    if (this.useKV) {
      await this._putToKV(cacheKey, response.clone(), ttl, tags, pathname);
    }
  }

  // ── Invalidación ──────────────────────────────────────────────────────────

  /**
   * Invalida todas las entradas que coincidan con los patterns dados.
   * Usado por el scheduled handler.
   */
  async invalidatePattern(patterns) {
    if (!this.useKV) {
      console.log('[Cache] KV no disponible, skipping pattern invalidation');
      return;
    }

    for (const pattern of patterns) {
      const basePrefix = `${KV_PREFIX}${pattern.startsWith('/') ? '' : '/'}${pattern}`;
      const listed = await this.env.CACHE_KV.list({ prefix: basePrefix, limit: 1000 });

      const deletePromises = listed.keys.map(async ({ name }) => {
        await this.env.CACHE_KV.delete(name);
        await this.env.CACHE_KV.put(
          `${KV_META_PREFIX}invalidated:${name}`,
          Date.now().toString(),
          { expirationTtl: 300 }
        );
      });

      await Promise.allSettled(deletePromises);
      console.log(`[Cache] Invalidated ${listed.keys.length} entries for pattern: ${pattern}`);
    }
  }

  /**
   * Invalida por tags (ej: invalidar todo 'markets').
   */
  async invalidateByTag(tag) {
    if (!this.useKV) return;

    const tagKey = `${KV_TAGS_PREFIX}${tag}`;
    const tagData = await this.env.CACHE_KV.get(tagKey, 'json');

    if (!tagData || !tagData.keys) return;

    const deletePromises = tagData.keys.map((key) =>
      this.env.CACHE_KV.delete(key)
    );

    await Promise.allSettled(deletePromises);
    await this.env.CACHE_KV.delete(tagKey);

    console.log(`[Cache] Invalidated tag '${tag}': ${tagData.keys.length} entries`);
  }

  /**
   * Purge hard de una URL exacta (útil para webhooks de invalidación).
   */
  async purge(url) {
    const request = new Request(url, { method: 'GET' });
    await this.cacheAPI.delete(request);

    if (this.useKV) {
      const kvKey = this.buildKVKey(url);
      await this.env.CACHE_KV.delete(kvKey);
    }
  }

  // ── KV internals ──────────────────────────────────────────────────────────

  async _getFromKV(cacheKey) {
    const url = typeof cacheKey === 'string' ? cacheKey : cacheKey.url;
    const kvKey = this.buildKVKey(url);

    try {
      const { value, metadata } = await this.env.CACHE_KV.getWithMetadata(kvKey, 'arrayBuffer');
      if (!value) return null;

      const headers = new Headers(metadata?.headers || {});
      headers.set('X-Cache-Source', 'KV');

      const response = new Response(value, { headers, status: metadata?.status || 200 });

      // Warm up L1 con lo que encontramos en KV
      this.ctx.waitUntil(this.cacheAPI.put(cacheKey, response.clone()));

      return response;
    } catch (err) {
      console.warn('[Cache] KV get error:', err.message);
      return null;
    }
  }

  async _putToKV(cacheKey, response, ttl, tags, pathname) {
    const url = typeof cacheKey === 'string' ? cacheKey : cacheKey.url;
    const kvKey = this.buildKVKey(url);

    try {
      const body = await response.arrayBuffer();
      const headersObj = Object.fromEntries(response.headers.entries());

      await this.env.CACHE_KV.put(kvKey, body, {
        expirationTtl: ttl,
        metadata: {
          headers: headersObj,
          status: response.status,
          pathname,
          tags,
          cachedAt: Date.now(),
        },
      });

      // Registrar key en los índices de tags
      if (tags && tags.length > 0) {
        await this._indexTags(kvKey, tags);
      }
    } catch (err) {
      console.error('[Cache] KV put error:', err.message);
    }
  }

  async _indexTags(kvKey, tags) {
    for (const tag of tags) {
      const tagKey = `${KV_TAGS_PREFIX}${tag}`;
      let tagData = await this.env.CACHE_KV.get(tagKey, 'json') || { keys: [] };

      if (!tagData.keys.includes(kvKey)) {
        tagData.keys.push(kvKey);
        // Mantener solo las últimas 500 keys por tag
        if (tagData.keys.length > 500) {
          tagData.keys = tagData.keys.slice(-500);
        }
        await this.env.CACHE_KV.put(tagKey, JSON.stringify(tagData), {
          expirationTtl: 86400, // 24h
        });
      }
    }
  }

  async _isInvalidated(pathname) {
    const metaKey = `${KV_META_PREFIX}invalidated:${KV_PREFIX}${pathname}`;
    const val = await this.env.CACHE_KV.get(metaKey);
    if (val !== null) return true;
    const metaKeyAlt = `${KV_META_PREFIX}invalidated:${KV_PREFIX}${pathname.replace(/\/$/, '')}`;
    if (metaKeyAlt !== metaKey) {
      const valAlt = await this.env.CACHE_KV.get(metaKeyAlt);
      if (valAlt !== null) return true;
    }
    return false;
  }
}
