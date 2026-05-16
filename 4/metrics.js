/**
 * MetricsCollector — Guarani Markets Edge Worker
 *
 * Registra métricas de cache en KV para monitoreo:
 *  - hits / misses / bypasses / errors
 *  - latencia promedio por ruta
 *  - Counters por hora (rolling window)
 *
 * Liviano — usa ctx.waitUntil para no bloquear.
 */

const METRICS_PREFIX = 'gm:metrics:';
const METRICS_TTL = 86400 * 7; // retener 7 días

export class MetricsCollector {
  constructor(env) {
    this.env = env;
    this.useKV = !!env.CACHE_KV;
    this.enabled = env.METRICS_ENABLED !== 'false';
  }

  record(type, pathname, latencyMs) {
    if (!this.enabled || !this.useKV) return;

    // No awaitar — fire and forget via waitUntil del caller
    this._record(type, pathname, latencyMs).catch((err) => {
      console.warn('[Metrics] Error recording:', err.message);
    });
  }

  async _record(type, pathname, latencyMs) {
    const hour = new Date().toISOString().slice(0, 13); // "2025-01-15T14"
    const counterKey = `${METRICS_PREFIX}${type}:${hour}`;
    const routeKey = `${METRICS_PREFIX}route:${pathname.replace(/\//g, '_')}:${hour}`;

    await Promise.allSettled([
      this._increment(counterKey),
      latencyMs !== undefined ? this._recordLatency(routeKey, latencyMs) : Promise.resolve(),
    ]);
  }

  async _increment(key) {
    const current = parseInt(await this.env.CACHE_KV.get(key) || '0');
    await this.env.CACHE_KV.put(key, (current + 1).toString(), {
      expirationTtl: METRICS_TTL,
    });
  }

  async _recordLatency(key, latencyMs) {
    const existing = await this.env.CACHE_KV.get(key, 'json') || { count: 0, total: 0, min: Infinity, max: 0 };
    await this.env.CACHE_KV.put(key, JSON.stringify({
      count: existing.count + 1,
      total: existing.total + latencyMs,
      avg: Math.round((existing.total + latencyMs) / (existing.count + 1)),
      min: Math.min(existing.min, latencyMs),
      max: Math.max(existing.max, latencyMs),
    }), { expirationTtl: METRICS_TTL });
  }

  /**
   * Obtiene resumen de métricas de las últimas N horas.
   */
  async getSummary(hours = 24) {
    if (!this.useKV) return { error: 'KV no disponible' };

    const now = new Date();
    const results = { hits: 0, misses: 0, bypasses: 0, errors: 0, hitRate: 0 };

    for (let i = 0; i < hours; i++) {
      const hour = new Date(now - i * 3600000).toISOString().slice(0, 13);

      const [hits, misses, bypasses, errors] = await Promise.all([
        this.env.CACHE_KV.get(`${METRICS_PREFIX}hit:${hour}`),
        this.env.CACHE_KV.get(`${METRICS_PREFIX}miss:${hour}`),
        this.env.CACHE_KV.get(`${METRICS_PREFIX}bypass:${hour}`),
        this.env.CACHE_KV.get(`${METRICS_PREFIX}error:${hour}`),
      ]);

      results.hits += parseInt(hits || '0');
      results.misses += parseInt(misses || '0');
      results.bypasses += parseInt(bypasses || '0');
      results.errors += parseInt(errors || '0');
    }

    const cacheable = results.hits + results.misses;
    results.hitRate = cacheable > 0 ? ((results.hits / cacheable) * 100).toFixed(1) + '%' : 'N/A';

    return results;
  }
}
