# GUARANI MARKETS — GUÍA COMPLETA DE DEPLOY
## Backend Auth System — Supabase Free Tier

---

## ÍNDICE
1. Variables de entorno
2. Setup Supabase
3. Deploy SQL schema
4. Deploy Edge Functions
5. Configurar Auth emails
6. Frontend integration
7. Testing checklist
8. Monitoreo Free Tier
9. Seguridad checklist
10. API reference

---

## 1. VARIABLES DE ENTORNO

### Frontend (.env.local)
```
NEXT_PUBLIC_SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
NEXT_PUBLIC_SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
NEXT_PUBLIC_SITE_URL=https://guaranimarkets.com
```

### Backend (Supabase Edge Functions Secrets)
Configurar en: Dashboard → Settings → Edge Functions → Add Secret
```
SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
SUPABASE_URL=https://xxxxxxxxxxxx.supabase.co
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
SITE_URL=https://guaranimarkets.com
ALLOWED_ORIGIN=https://guaranimarkets.com
CLEANUP_SECRET=genera-un-string-random-de-32-chars-aqui
```

Para generar CLEANUP_SECRET: `openssl rand -hex 32`

---

## 2. SETUP SUPABASE (paso a paso)

### 2.1 Crear proyecto
1. Ir a https://supabase.com → "New project"
2. Nombre: `guarani-markets`
3. Región: South America (São Paulo) → reduce latencia para Paraguay
4. Password: genera uno fuerte y guárdalo

### 2.2 Configurar Auth
Dashboard → Authentication → Settings:

**Email Auth:**
- Enable email confirmations: ✅ ON
- Secure email change: ✅ ON
- Enable password recovery: ✅ ON

**JWT Settings:**
- JWT expiry: 3600 (1 hora) — más seguro que el default de 1 semana

**Rate Limiting (Supabase built-in):**
- Rate limit for email sign-ups: 30 per hour ← ya viene configurado
- Rate limit for email sign-ins: 100 per hour ← ya viene configurado

### 2.3 Configurar URL de redirección
Dashboard → Authentication → URL Configuration:
- Site URL: `https://guaranimarkets.com`
- Redirect URLs (agregar todos):
  - `https://guaranimarkets.com/auth/callback`
  - `https://guaranimarkets.com/auth/verify-email`
  - `https://guaranimarkets.com/auth/reset-password`
  - `http://localhost:3000/auth/callback` (desarrollo)

### 2.4 Configurar Email Templates
Dashboard → Authentication → Email Templates:

**Confirm signup:**
```html
<h2>Confirma tu cuenta en Guaraní Markets</h2>
<p>Hola, gracias por registrarte. Haz click en el botón para verificar tu email:</p>
<a href="{{ .ConfirmationURL }}" style="background:#2563eb;color:white;padding:12px 24px;text-decoration:none;border-radius:6px;display:inline-block">Verificar email</a>
<p>Este enlace expira en 24 horas.</p>
<p><small>Si no creaste esta cuenta, puedes ignorar este email.</small></p>
```

**Password Reset:**
```html
<h2>Restablecer contraseña — Guaraní Markets</h2>
<p>Recibimos una solicitud para restablecer tu contraseña.</p>
<a href="{{ .ConfirmationURL }}" style="background:#2563eb;color:white;padding:12px 24px;text-decoration:none;border-radius:6px;display:inline-block">Restablecer contraseña</a>
<p>Este enlace expira en 1 hora. Si no solicitaste esto, ignora este email.</p>
```

---

## 3. DEPLOY SQL SCHEMA

### Opción A: Supabase Dashboard SQL Editor
1. Dashboard → SQL Editor → New Query
2. Pegar el contenido completo de `guarani_markets_schema.sql`
3. Click "Run" (F5)
4. Verificar que no hay errores

### Opción B: Supabase CLI (recomendado para producción)
```bash
# Instalar CLI
npm install -g supabase

# Login
supabase login

# Link al proyecto
supabase link --project-ref xxxxxxxxxxxx

# Aplicar schema
supabase db push --db-url "postgresql://postgres:[password]@db.xxxxxxxxxxxx.supabase.co:5432/postgres"

# O via migration
supabase migration new initial_schema
# Copiar SQL al archivo generado
supabase db push
```

### Verificar deployment
```sql
-- En SQL Editor, verificar tablas creadas:
SELECT tablename FROM pg_tables WHERE schemaname = 'public';

-- Verificar RLS habilitado:
SELECT tablename, rowsecurity FROM pg_tables 
WHERE schemaname = 'public' AND rowsecurity = true;

-- Verificar policies:
SELECT schemaname, tablename, policyname, cmd 
FROM pg_policies WHERE schemaname = 'public';

-- Verificar funciones:
SELECT routine_name FROM information_schema.routines 
WHERE routine_schema = 'public';
```

---

## 4. DEPLOY EDGE FUNCTIONS

### Estructura de archivos
```
supabase/
  functions/
    _shared/
      cors.ts
      supabase.ts
    auth-register/
      index.ts
    auth-login/
      index.ts
    auth-logout/
      index.ts
    auth-reset-password/
      index.ts
    profile-update/
      index.ts
    get-leaderboard/
      index.ts
    cleanup/
      index.ts
```

### Deploy todas las funciones
```bash
# Deploy todas
supabase functions deploy --no-verify-jwt auth-register
supabase functions deploy --no-verify-jwt auth-login
supabase functions deploy auth-logout
supabase functions deploy auth-reset-password
supabase functions deploy profile-update
supabase functions deploy --no-verify-jwt get-leaderboard
supabase functions deploy cleanup

# Configurar secrets
supabase secrets set CLEANUP_SECRET=your-secret-here
supabase secrets set SITE_URL=https://guaranimarkets.com
supabase secrets set ALLOWED_ORIGIN=https://guaranimarkets.com
```

### Endpoints resultantes
```
POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-register
POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-login
POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-logout
POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-reset-password
PATCH https://xxxxxxxxxxxx.supabase.co/functions/v1/profile-update
GET  https://xxxxxxxxxxxx.supabase.co/functions/v1/get-leaderboard
```

---

## 5. CONFIGURAR CLEANUP AUTOMÁTICO

Como el Free Tier no incluye pg_cron, usar GitHub Actions:

### .github/workflows/cleanup.yml
```yaml
name: DB Cleanup
on:
  schedule:
    - cron: '0 3 * * *'  # 3 AM UTC diario

jobs:
  cleanup:
    runs-on: ubuntu-latest
    steps:
      - name: Call cleanup function
        run: |
          curl -X POST \
            "https://xxxxxxxxxxxx.supabase.co/functions/v1/cleanup" \
            -H "x-cleanup-secret: ${{ secrets.CLEANUP_SECRET }}" \
            -H "apikey: ${{ secrets.SUPABASE_ANON_KEY }}"
```

Agregar secrets en GitHub → Settings → Secrets:
- `CLEANUP_SECRET`
- `SUPABASE_ANON_KEY`

---

## 6. FRONTEND INTEGRATION (Next.js 14+)

### 6.1 Instalar dependencias
```bash
npm install @supabase/supabase-js @supabase/ssr
```

### 6.2 Generar tipos TypeScript
```bash
supabase gen types typescript --project-id xxxxxxxxxxxx > src/lib/database.types.ts
```

### 6.3 Middleware para proteger rutas
```typescript
// middleware.ts
import { createServerClient } from '@supabase/ssr'
import { NextResponse } from 'next/server'
import type { NextRequest } from 'next/server'

const PROTECTED_ROUTES = ['/dashboard', '/profile', '/trade']
const AUTH_ROUTES = ['/login', '/register']

export async function middleware(request: NextRequest) {
  const response = NextResponse.next()
  
  const supabase = createServerClient(
    process.env.NEXT_PUBLIC_SUPABASE_URL!,
    process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
    {
      cookies: {
        get(name) { return request.cookies.get(name)?.value },
        set(name, value, options) { response.cookies.set({ name, value, ...options }) },
        remove(name, options) { response.cookies.set({ name, value: '', ...options }) },
      },
    }
  )

  const { data: { session } } = await supabase.auth.getSession()
  const path = request.nextUrl.pathname

  if (PROTECTED_ROUTES.some(r => path.startsWith(r)) && !session) {
    return NextResponse.redirect(new URL('/login', request.url))
  }

  if (AUTH_ROUTES.includes(path) && session) {
    return NextResponse.redirect(new URL('/dashboard', request.url))
  }

  return response
}

export const config = {
  matcher: ['/((?!_next/static|_next/image|favicon.ico|api).*)'],
}
```

### 6.4 Auth callback handler
```typescript
// app/auth/callback/route.ts
import { createServerClient } from '@supabase/ssr'
import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

export async function GET(request: Request) {
  const { searchParams, origin } = new URL(request.url)
  const code = searchParams.get('code')

  if (code) {
    const cookieStore = cookies()
    const supabase = createServerClient(
      process.env.NEXT_PUBLIC_SUPABASE_URL!,
      process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
      {
        cookies: {
          get(name) { return cookieStore.get(name)?.value },
          set(name, value, options) { cookieStore.set({ name, value, ...options }) },
          remove(name, options) { cookieStore.set({ name, value: '', ...options }) },
        },
      }
    )
    
    const { error } = await supabase.auth.exchangeCodeForSession(code)
    if (!error) {
      return NextResponse.redirect(`${origin}/dashboard`)
    }
  }

  return NextResponse.redirect(`${origin}/auth/error`)
}
```

---

## 7. TESTING CHECKLIST

### Auth flows
```bash
# 1. Register
curl -X POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-register \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR_ANON_KEY" \
  -d '{"email":"test@example.com","password":"password123","username":"testuser"}'

# 2. Login
curl -X POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-login \
  -H "Content-Type: application/json" \
  -H "apikey: YOUR_ANON_KEY" \
  -d '{"email":"test@example.com","password":"password123"}'

# 3. Get leaderboard
curl https://xxxxxxxxxxxx.supabase.co/functions/v1/get-leaderboard \
  -H "apikey: YOUR_ANON_KEY"

# 4. Rate limit test (ejecutar 6 veces rápido)
for i in {1..6}; do
  curl -X POST https://xxxxxxxxxxxx.supabase.co/functions/v1/auth-login \
    -H "Content-Type: application/json" \
    -H "apikey: YOUR_ANON_KEY" \
    -d '{"email":"test@example.com","password":"wrong"}'
done
```

### RLS verification
```sql
-- En SQL Editor, simular usuario anónimo:
SET ROLE anon;
SELECT * FROM profiles LIMIT 5; -- Solo debe ver activos+verificados
SELECT balance FROM profiles;   -- Debe funcionar (campo público)

-- Simular usuario autenticado:
SET LOCAL ROLE authenticated;
SET LOCAL "request.jwt.claims" = '{"sub":"user-uuid-here"}';
SELECT * FROM profiles WHERE id = 'user-uuid-here'; -- Debe ver el suyo
SELECT * FROM profiles WHERE id != 'user-uuid-here'; -- Solo activos/verificados
```

---

## 8. MONITOREO FREE TIER

### Límites Supabase Free Tier
| Recurso | Límite | Estrategia |
|---------|--------|------------|
| Database | 500 MB | ip_logs con TTL 90 días |
| Bandwidth | 5 GB/mes | Cachear leaderboard en cliente |
| Edge Functions | 500K invocaciones/mes | Rate limiting reduce abuso |
| Auth MAU | 50,000 usuarios | Suficiente para MVP |
| Storage | 1 GB | Avatares <= 200KB cada uno |

### Queries de monitoreo
```sql
-- Tamaño de tablas
SELECT 
  tablename,
  pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Usuarios activos últimos 30 días
SELECT COUNT(*) FROM profiles WHERE last_seen_at > NOW() - INTERVAL '30 days';

-- Intentos de login fallidos últimas 24h
SELECT ip_address, COUNT(*) as attempts
FROM ip_logs 
WHERE event_type = 'login_failed' AND created_at > NOW() - INTERVAL '24 hours'
GROUP BY ip_address ORDER BY attempts DESC LIMIT 20;

-- Rate limits activos
SELECT identifier, action, attempts, blocked_until 
FROM rate_limits WHERE blocked_until > NOW();
```

---

## 9. SEGURIDAD CHECKLIST

### ✅ Implementado en este sistema
- [x] RLS en todas las tablas sensibles
- [x] Rate limiting por IP y por email
- [x] Anti brute-force con backoff progresivo
- [x] IP logging de todos los eventos auth
- [x] Device fingerprinting básico (hashed)
- [x] Anti-multiaccount detection
- [x] Email verification obligatoria
- [x] Sesiones con expiración
- [x] CORS configurado
- [x] Inputs sanitizados y validados
- [x] Errores genéricos (no revelan info)
- [x] Moneda virtual claramente separada
- [x] Balances no negativos (constraint DB)
- [x] Admin flags solo via service role
- [x] Cleanup automático de datos viejos

### ⚠️ A implementar en producción
- [ ] HTTPS obligatorio (Supabase lo provee)
- [ ] WAF (Cloudflare Free es suficiente)
- [ ] Backup automático (Supabase Pro feature)
- [ ] Alertas de intentos de acceso sospechosos
- [ ] 2FA para cuentas admin
- [ ] Audit log para cambios de balance

### 🔑 Nunca hacer
- ❌ Exponer SERVICE_ROLE_KEY al cliente
- ❌ Desactivar RLS en tablas con datos financieros
- ❌ Ejecutar balance changes desde el cliente
- ❌ Confiar en metadata del JWT sin validar en DB
- ❌ Retornar errores SQL raw al usuario

---

## 10. API REFERENCE

### Profiles (via Supabase client)
```typescript
// GET - propio perfil
const { data } = await supabase.from('profiles').select('*').single()

// GET - perfil público por username
const { data } = await supabase
  .from('profiles')
  .select('username, display_name, avatar_url, rank_score, wins, losses')
  .eq('username', 'player123')
  .single()

// GET - leaderboard
const { data } = await supabase
  .from('leaderboard')
  .select('*')
  .range(0, 49)

// PATCH - actualizar perfil (campos permitidos via Edge Function)
// Usar: PATCH /functions/v1/profile-update
```

### Balance Updates (solo desde server/Edge Functions)
```typescript
// NUNCA desde el cliente. Solo service role:
await supabase.rpc('credit_user', { user_id, amount, reason })
await supabase.rpc('debit_user', { user_id, amount, reason })
// Implementar estas funciones con validaciones de negocio
```

### Leaderboard realtime (opcional)
```typescript
const channel = supabase
  .channel('leaderboard-changes')
  .on('postgres_changes', 
    { event: 'UPDATE', schema: 'public', table: 'profiles', filter: 'status=eq.active' },
    (payload) => { /* refetch top 50 */ }
  )
  .subscribe()
```
