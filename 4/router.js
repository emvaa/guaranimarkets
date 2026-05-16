/**
 * Router — Guarani Markets Edge Worker
 *
 * Define qué rutas se cachean, con qué TTL,
 * y cuáles NUNCA deben tocarse (operaciones críticas).
 */

// ── TTLs en segundos por tipo de ruta ─────────────────────────────────────────
const ROUTE_CONFIGS = [
  // ── Homepage ────────────────────────────────────────────────────────────────
  {
    pattern: /^\/$/,
    name: 'homepage',
    ttl: 3600,           // 1 hora
    swr: 7200,           // stale-while-revalidate: 2 horas
    tags: ['homepage'],
    priority: 10,
  },
  {
    pattern: /^\/home$/,
    name: 'homepage-alias',
    ttl: 3600,
    swr: 7200,
    tags: ['homepage'],
    priority: 10,
  },

  // ── Leaderboard ─────────────────────────────────────────────────────────────
  {
    pattern: /^\/api\/leaderboard/,
    name: 'leaderboard',
    ttl: 300,            // 5 minutos — cambia frecuentemente
    swr: 600,
    tags: ['leaderboard'],
    priority: 20,
  },
  {
    pattern: /^\/leaderboard/,
    name: 'leaderboard-page',
    ttl: 300,
    swr: 600,
    tags: ['leaderboard'],
    priority: 20,
  },

  // ── Market Summaries ────────────────────────────────────────────────────────
  {
    pattern: /^\/api\/markets\/summary/,
    name: 'market-summary',
    ttl: 120,            // 2 minutos — datos de mercado
    swr: 300,
    tags: ['markets', 'summary'],
    priority: 30,
  },
  {
    pattern: /^\/api\/markets\/[^/]+\/summary$/,
    name: 'market-detail-summary',
    ttl: 60,             // 1 minuto — resumen de mercado específico
    swr: 180,
    tags: ['markets', 'summary'],
    priority: 35,
  },

  // ── Trending Markets ─────────────────────────────────────────────────────────
  {
    pattern: /^\/api\/markets\/trending/,
    name: 'trending-markets',
    ttl: 300,            // 5 minutos
    swr: 600,
    tags: ['markets', 'trending'],
    priority: 40,
  },
  {
    pattern: /^\/markets\/trending/,
    name: 'trending-page',
    ttl: 300,
    swr: 600,
    tags: ['markets', 'trending'],
    priority: 40,
  },

  // ── Featured Markets ─────────────────────────────────────────────────────────
  {
    pattern: /^\/api\/markets\/featured/,
    name: 'featured-markets',
    ttl: 900,            // 15 minutos — cambia menos seguido
    swr: 1800,
    tags: ['markets', 'featured'],
    priority: 50,
  },
  {
    pattern: /^\/markets\/featured/,
    name: 'featured-page',
    ttl: 900,
    swr: 1800,
    tags: ['markets', 'featured'],
    priority: 50,
  },

  // ── Assets estáticos ─────────────────────────────────────────────────────────
  {
    pattern: /\.(js|css|woff2?|ttf|ico|svg|png|jpg|webp)(\?.*)?$/,
    name: 'static-assets',
    ttl: 86400,          // 24 horas
    swr: 604800,         // 7 días stale-while-revalidate
    tags: ['static'],
    priority: 5,
  },
];

// ── Rutas que NUNCA se cachean ─────────────────────────────────────────────────
const NON_CACHEABLE_PATTERNS = [
  // Apuestas
  /^\/api\/bets/,
  /^\/api\/bet/,
  /^\/bets/,

  // Balances y wallets
  /^\/api\/balance/,
  /^\/api\/wallet/,
  /^\/api\/account/,
  /^\/api\/portfolio/,

  // Operaciones críticas
  /^\/api\/trade/,
  /^\/api\/order/,
  /^\/api\/transaction/,
  /^\/api\/withdraw/,
  /^\/api\/deposit/,
  /^\/api\/transfer/,

  // Auth
  /^\/api\/auth/,
  /^\/api\/login/,
  /^\/api\/logout/,
  /^\/api\/register/,
  /^\/api\/token/,
  /^\/api\/refresh/,

  // Datos de usuario
  /^\/api\/user/,
  /^\/api\/me/,
  /^\/api\/profile/,
  /^\/api\/settings/,
  /^\/api\/notifications/,

  // Webhooks y eventos en tiempo real
  /^\/api\/webhook/,
  /^\/api\/events/,
  /^\/ws\//,            // WebSockets
  /^\/socket/,

  // Admin
  /^\/admin/,
  /^\/api\/admin/,
];

export class Router {
  constructor(env) {
    this.env = env;
    this.defaultTTL = parseInt(env.DEFAULT_TTL || '60');
  }

  /**
   * Retorna true si la ruta NO debe cachearse nunca.
   */
  isNonCacheable(pathname) {
    return NON_CACHEABLE_PATTERNS.some((pattern) => pattern.test(pathname));
  }

  /**
   * Retorna el TTL en segundos para una ruta cacheable.
   * Usa el ROUTE_CONFIGS de mayor prioridad (número más bajo).
   */
  getTTL(pathname) {
    const match = this._findRoute(pathname);
    if (!match) return this.defaultTTL;

    // Override desde env para ajuste en caliente
    const envKey = `TTL_${match.name.toUpperCase().replace(/-/g, '_')}`;
    if (this.env[envKey]) {
      return parseInt(this.env[envKey]);
    }

    return match.ttl;
  }

  /**
   * Retorna la config completa de la ruta.
   */
  getRouteConfig(pathname) {
    return this._findRoute(pathname);
  }

  /**
   * Retorna los cache tags para una ruta (usado en invalidación).
   */
  getCacheTags(pathname) {
    const match = this._findRoute(pathname);
    return match ? match.tags : [];
  }

  _findRoute(pathname) {
    return ROUTE_CONFIGS
      .filter((r) => r.pattern.test(pathname))
      .sort((a, b) => a.priority - b.priority)[0] || null;
  }

  /**
   * Genera el header Cache-Control correcto para la ruta.
   */
  buildCacheControl(pathname) {
    const config = this._findRoute(pathname);
    if (!config) return `public, max-age=${this.defaultTTL}`;

    return [
      'public',
      `max-age=${config.ttl}`,
      `stale-while-revalidate=${config.swr}`,
      'stale-if-error=86400',  // servir stale hasta 24h si el origen falla
    ].join(', ');
  }
}

export { ROUTE_CONFIGS, NON_CACHEABLE_PATTERNS };
