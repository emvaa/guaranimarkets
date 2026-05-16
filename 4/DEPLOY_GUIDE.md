# Guarani Markets — Edge Cache Worker
## Guía de Deploy y Configuración Cloudflare

---

## Arquitectura

```
Cliente
  │
  ▼
Cloudflare Edge (PoP más cercano)
  │
  ├── [Cache HIT]  ──────────────────────────────► Respuesta inmediata (<5ms)
  │
  ├── [Cache MISS, L1]
  │     ├── KV lookup (L2 cross-region, ~10ms)
  │     │     └── [KV HIT] ──────────────────────► Respuesta + warm L1
  │     └── [KV MISS] ──────────────────────────► Fetch origen
  │
  └── Backend Financiero (origin.guaranimarkets.com)
```

### Workers desplegados
| Worker | Propósito | URL |
|--------|-----------|-----|
| `guarani-markets-edge` | Cache principal | `guaranimarkets.com/*` |
| `guarani-markets-purge` | API de invalidación | `purge.guaranimarkets.com/*` |

---

## TTLs de Cache

| Ruta | TTL | Stale-While-Revalidate | Tag |
|------|-----|------------------------|-----|
| `/` (homepage) | 3600s (1h) | 7200s | `homepage` |
| `/leaderboard`, `/api/leaderboard*` | 300s (5m) | 600s | `leaderboard` |
| `/api/markets/summary*` | 120s (2m) | 300s | `markets, summary` |
| `/api/markets/trending*` | 300s (5m) | 600s | `markets, trending` |
| `/api/markets/featured*` | 900s (15m) | 1800s | `markets, featured` |
| Assets estáticos (`.js`, `.css`, etc.) | 86400s (24h) | 604800s | `static` |

### Rutas NUNCA cacheadas
`/api/bets*` · `/api/balance*` · `/api/wallet*` · `/api/trade*` · `/api/order*`
`/api/transaction*` · `/api/withdraw*` · `/api/deposit*` · `/api/auth*`
`/api/user*` · `/api/me*` · `/admin*` · `/ws/*` · `/socket*`

---

## Paso 1: Prerrequisitos

```bash
# Instalar Wrangler CLI
npm install -g wrangler

# Autenticarse con Cloudflare
wrangler login

# Verificar cuenta
wrangler whoami
```

---

## Paso 2: Clonar y configurar el proyecto

```bash
git clone <tu-repo>/guarani-markets-worker
cd guarani-markets-worker
npm install
```

---

## Paso 3: Crear KV Namespace

```bash
# Crear namespace de producción
npm run kv:create
# Output: { id: "abc123...", title: "guarani-markets-edge-CACHE_KV" }

# Crear namespace de preview (para wrangler dev)
npm run kv:create-preview
# Output: { id: "xyz789...", preview_id: "xyz789..." }
```

**Importante:** Copiar los IDs generados y reemplazarlos en `wrangler.toml`:
```toml
[[kv_namespaces]]
binding    = "CACHE_KV"
id         = "abc123..."       # ← reemplazar
preview_id = "xyz789..."       # ← reemplazar
```

Hacer lo mismo en `wrangler.invalidation.toml` con el mismo `id` de producción.

---

## Paso 4: Configurar Secrets

```bash
# Token que el Worker envía al backend para autenticarse
npm run secret:worker-token
# Prompt: Ingresá el valor del secret: [tu-token-seguro]

# Token para la API de invalidación (usada por el backend)
npm run secret:purge-token
# Prompt: Ingresá el valor del secret: [tu-token-purge-seguro]
```

**Generar tokens seguros:**
```bash
openssl rand -base64 32
```

---

## Paso 5: Actualizar wrangler.toml

```toml
[vars]
ORIGIN_HOSTNAME = "origin.guaranimarkets.com"  # ← Tu backend real (sin https://)
```

---

## Paso 6: Configurar Cloudflare DNS

En el dashboard de Cloudflare (`dash.cloudflare.com`):

1. **Zona:** `guaranimarkets.com`
2. **DNS → Add record:**
   ```
   Type: CNAME
   Name: origin
   Target: tu-backend-real.com (o IP con A record)
   Proxy: OFF (⚠️ el origen no debe ir por Cloudflare directo)
   ```
3. **Para el worker de purge:**
   ```
   Type: CNAME
   Name: purge
   Target: guaranimarkets.com
   Proxy: ON (naranja)
   ```

---

## Paso 7: Deploy

```bash
# Dev local (sin KV real, sin rutas)
npm run dev

# Deploy a producción
npm run deploy

# Deploy worker de invalidación
npm run deploy:purge-worker

# Deploy a staging
npm run deploy:staging
```

**Output esperado:**
```
✅ Deployed guarani-markets-edge (1.2 MB)
   https://guarani-markets-edge.TU-SUBDOMAIN.workers.dev

   Routes:
     guaranimarkets.com/*
     www.guaranimarkets.com/*

   KV Namespaces:
     CACHE_KV: abc123...

   Cron Triggers:
     */5 * * * *
     */15 * * * *
     0 * * * *
```

---

## Paso 8: Configurar Page Rules / Cache Rules (Cloudflare Dashboard)

En **Caching → Cache Rules**, crear las siguientes reglas:

### Regla 1: Bypass cache para rutas críticas
```
Condición:
  URI Path matches regex: ^/(api/(bets|balance|wallet|trade|order|transaction|withdraw|deposit|auth|user|me)|admin|ws/)

Acción:
  Cache status: Bypass
```

### Regla 2: Cache agresivo para assets estáticos
```
Condición:
  URI Path ends with: .js, .css, .woff2, .png, .webp, .svg

Acción:
  Cache status: Cache Everything
  Edge TTL: 1 day
  Browser TTL: 1 day
```

---

## Paso 9: Headers de seguridad (opcional pero recomendado)

En **Security → Security Headers**:
```
Content-Security-Policy: default-src 'self'; connect-src 'self' wss://guaranimarkets.com
Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
```

---

## API de Invalidación

El worker de purge expone un endpoint interno para invalidar cache desde tu backend:

### Purge por URLs específicas
```bash
curl -X POST https://purge.guaranimarkets.com/purge \
  -H "Authorization: Bearer TU_PURGE_SECRET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "urls": [
      "https://guaranimarkets.com/api/markets/trending",
      "https://guaranimarkets.com/api/leaderboard"
    ]
  }'
```

### Purge por tag
```bash
curl -X POST https://purge.guaranimarkets.com/purge \
  -H "Authorization: Bearer TU_PURGE_SECRET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "tags": ["leaderboard", "markets"] }'
```

### Purge por pattern
```bash
curl -X POST https://purge.guaranimarkets.com/purge \
  -H "Authorization: Bearer TU_PURGE_SECRET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "pattern": "markets/summary" }'
```

---

## Variables de Entorno — Referencia Completa

| Variable | Tipo | Descripción | Ejemplo |
|----------|------|-------------|---------|
| `ORIGIN_HOSTNAME` | var | Hostname del backend (sin https://) | `origin.guaranimarkets.com` |
| `ENVIRONMENT` | var | Entorno actual | `production` |
| `DEFAULT_TTL` | var | TTL fallback en segundos | `60` |
| `METRICS_ENABLED` | var | Activar métricas en KV | `true` |
| `TTL_HOMEPAGE` | var | Override TTL homepage | `3600` |
| `TTL_LEADERBOARD` | var | Override TTL leaderboard | `300` |
| `TTL_MARKET_SUMMARY` | var | Override TTL summaries | `120` |
| `TTL_TRENDING_MARKETS` | var | Override TTL trending | `300` |
| `TTL_FEATURED_MARKETS` | var | Override TTL featured | `900` |
| `TTL_STATIC_ASSETS` | var | Override TTL assets | `86400` |
| `WORKER_SECRET_TOKEN` | **secret** | Token que el worker manda al origen | `openssl rand -base64 32` |
| `PURGE_SECRET_TOKEN` | **secret** | Token para la API de purge | `openssl rand -base64 32` |
| `CACHE_KV` | KV binding | Namespace KV para L2 cache + métricas | (KV namespace ID) |

---

## Monitoreo

### Ver logs en tiempo real
```bash
npm run tail
# Filtra solo errores:
wrangler tail --status error
```

### Headers de respuesta para debuggear
| Header | Valores posibles | Significado |
|--------|-----------------|-------------|
| `X-Cache` | `HIT`, `MISS` | Servido desde cache o no |
| `X-Cache-Source` | `KV` | Vino del L2 KV |
| `X-Cache-Age` | número | Segundos desde que se cacheó |
| `X-Cache-TTL` | número | TTL configurado para esa ruta |
| `X-Edge-Latency` | `12ms` | Tiempo total en el worker |
| `X-Worker-Version` | `1.0.0` | Versión del worker |

### Métricas en KV
Las métricas se guardan en KV con keys como:
```
gm:metrics:hit:2025-01-15T14      → contador de hits esa hora
gm:metrics:miss:2025-01-15T14     → contador de misses esa hora
gm:metrics:route:_api_leaderboard:2025-01-15T14  → latencia por ruta
```

---

## Invalidación Programada (Cron)

| Cron | Qué invalida |
|------|--------------|
| `*/5 * * * *` | leaderboard, trending |
| `*/15 * * * *` | market summaries, featured |
| `0 * * * *` | homepage |

Para cambiar la frecuencia, editar `wrangler.toml → [triggers] crons`.

---

## Estructura del proyecto

```
guarani-markets-worker/
├── src/
│   ├── worker.js              # Entry point principal
│   ├── router.js              # Rutas, TTLs, non-cacheable patterns
│   ├── cache.js               # L1 (Cache API) + L2 (KV)
│   ├── optimizer.js           # Compresión JSON, ETag, security headers
│   ├── metrics.js             # Contadores en KV
│   └── invalidation-worker.js # Worker separado para purge API
├── wrangler.toml              # Config worker principal
├── wrangler.invalidation.toml # Config worker de purge
├── package.json
├── .dev.vars                  # Variables locales (gitignored)
└── .gitignore
```

---

## Troubleshooting

### El worker no cachea las rutas esperadas
1. Verificar que el `ORIGIN_HOSTNAME` no incluya `https://`
2. Chequear que el origen responde con `Cache-Control: public` (o el worker lo sobreescribe)
3. Revisar logs con `wrangler tail`

### Error 401 en la API de purge
El `PURGE_SECRET_TOKEN` no coincide. Verificar con:
```bash
wrangler secret list
```

### KV no disponible
Si no usás KV, el sistema cae automáticamente a solo L1 (Cache API). No es un error crítico.

### Cache hits bajos
Verificar que los query params de tracking (`utm_*`, `fbclid`) estén siendo eliminados en `PayloadOptimizer.buildKey()`.
