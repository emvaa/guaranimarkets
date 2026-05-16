# Guarani Markets — Contexto del Proyecto

## Visión General

Plataforma paraguaya de mercados de predicción (prediction markets).
Arquitectura modular, multi-servicio, optimizada para free tiers.

## Módulos

### /1 — Frontend Público
- **Runtime**: Cloudflare Pages
- **Stack**: SvelteKit 5 + Tailwind CSS v4 + TypeScript 6
- **Función**: Landing, exploración de mercados, dashboard de usuario, trades
- **Auth**: Supabase Edge Functions (auth-login, auth-register, etc.)
- **API**: Go backend a través del edge worker de Cloudflare

### /2 — Sistema Auth + Usuarios
- **Runtime**: Supabase (PostgreSQL + Edge Functions)
- **Stack**: PostgreSQL (pg_cron, pg_trgm) + Deno Edge Functions
- **Función**: Registro, login, perfiles, leaderboard, rate limiting, anti-multiaccount
- **Comunicación**: REST vía Edge Functions + Supabase Data API con RLS

### /3 — Financial Core
- **Runtime**: Oracle Cloud Free Tier / Docker
- **Stack**: Go 1.23 + Fiber v2 + modernc/sqlite (pure Go SQLite)
- **Función**: AMM x*y=k, mercados, apuestas, ledger contable, resoluciones
- **API**: REST en `/api/v1` (21 endpoints)
- **DB**: SQLite WAL mode (una conexión, serializada)

### /4 — Edge Cache Layer
- **Runtime**: Cloudflare Workers + KV
- **Stack**: JavaScript Workers + Cache API + KV
- **Función**: Cache de dos capas (L1 Cache API + L2 KV), invalidación por cron/tag/pattern
- **Workers**: `guarani-markets-edge` (cache) + `guarani-markets-purge` (invalidación)

### /5 — Admin Panel
- **Runtime**: Cloudflare Pages
- **Stack**: SvelteKit 5 + Tailwind CSS v4 + TypeScript 6
- **Función**: Gestión de mercados, usuarios, fichas, moderación, logs
- **Auth**: Supabase (verifica `is_admin` en profile)

### /6 — Design System
- **Runtime**: No runtime (archivo HTML estático)
- **Stack**: CSS Custom Properties + HTML puro
- **Función**: Referencia visual de colores, tipografía, componentes y patrones UI

## Arquitectura de Comunicación

```
Usuario → Cloudflare Pages (/1)
             ↓
         Cloudflare Worker (/4) — capa de cache
             ↓
    ┌───────────────────────┐
    │  Go Backend (/3)      │  ← Admin Panel (/5) también llama directo
    │  api/v1               │
    └───────────────────────┘
             ↑
         Supabase (/2) — auth + perfiles
```

### Rutas de API

| Módulo | Ruta Base (Runtime) | Autenticación |
|--------|---------------------|---------------|
| Go Backend | `runtime-config.json → api_base_url` | X-API-Key / X-Account-ID |
| Supabase Auth | `runtime-config.json → supabase_url/functions/v1/` | anon key + JWT |
| Supabase Data | `runtime-config.json → supabase_url/rest/v1/` | anon key + JWT |

> ⚠️ Ninguna URL está hardcodeada. Todo se resuelve desde `runtime-config.json`.

### Endpoints Principales (Go Backend)

- `GET /health`, `GET /ready` — Health checks
- `GET /poll/markets/:id/odds`, `GET /poll/odds` — Polling optimizado con ETag
- `GET /markets`, `GET /markets/:id` — Mercados (lectura pública)
- `GET /markets/:id/snapshot`, `/markets/:id/bets` — Datos de mercado
- `POST /markets`, `/markets/:id/pause|resume|resolve|cancel` — Admin
- `POST /bets`, `POST /bets/quote`, `GET /bets/:id` — Apuestas
- `POST /accounts`, `GET /accounts/:id`, `/balance`, `/ledger`, `/bets` — Cuentas
- `POST /accounts/:id/deposit` — Depósitos (admin)
- `GET /audit/:resource_type/:resource_id` — Auditoría

### Envíroment Variables

Ver `.env.example` en cada módulo.

## Runtime Config Dinámica

El backend financiero NO tiene dominio fijo. Usa Cloudflare Tunnel temporal con URLs `trycloudflare.com` dinámicas.

### Sistema de Runtime Config

Cada frontend (`/1` y `/5`) carga un archivo `runtime-config.json` desde `/static/` al iniciar.

**Archivo:** `static/runtime-config.json`
```json
{
  "api_base_url": "",
  "workers_base_url": "",
  "supabase_url": "",
  "supabase_anon_key": "",
  "admin_api_key": ""
}
```

**Flujo de carga:**
1. Al iniciar, `$lib/runtime.ts` hace `fetch('/runtime-config.json')`
2. Si existe, mergea con defaults
3. Si falla (dev local), usa fallback de `import.meta.env`
4. Las funciones API (`api.ts`, `supabase.ts`) llaman `ensureConfig()` antes de cada request

**Cómo cambiar la URL del túnel:**
Solo modificar `runtime-config.json` en Cloudflare Pages. Sin recompilar, sin redeploy.

**Prioridad de resolución:**
1. `runtime-config.json` (producción)
2. Variables `VITE_*` en `.env.local` (desarrollo)
3. Defaults hardcodeados (`/api/v1` para API)

### Loader principal: `$lib/runtime.ts`
```ts
ensureConfig()          → Promise<RuntimeConfig>  // carga y cachea
getConfig()             → RuntimeConfig           // solo si ya cargó
```

### Módulos que usan runtime config

| Módulo | Archivo | Configuración |
|--------|---------|---------------|
| Frontend `/1` | `src/lib/runtime.ts` | api_base_url, workers_base_url, supabase_url, anon_key |
| Frontend `/1` | `src/lib/api.ts` | `ensureConfig().api_base_url` para cada request |
| Frontend `/1` | `src/lib/supabase.ts` | `ensureConfig()` para url + anon_key, cliente lazy |
| Admin `/5` | `src/lib/runtime.ts` | + admin_api_key |
| Admin `/5` | `src/lib/api.ts` | `ensureConfig()` para api_base_url + supabase |

## Convenciones

- **Moneda**: ₲ Guaraníes (PYG). Precios de contratos en centavos (0-100¢)
- **Idioma**: Español paraguayo
- **Unidad monetaria backend**: micro-unidades (1 = 1_000_000 micro)
- **Cache**: Edge worker cachea GETs públicos, invalida por cron
- **Auth**: Supabase Auth con sesiones JWT + Edge Functions para lógica sensible
