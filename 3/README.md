# Guarani Markets — Financial Core

Núcleo financiero de prediction markets binarios con AMM x\*y=k, ledger append-only y payouts atómicos.

## Stack

| Componente | Tecnología |
|---|---|
| Lenguaje | Go 1.22 |
| HTTP | Fiber v2 |
| Base de datos | SQLite WAL (modernc/sqlite — puro Go) |
| Driver producción | modernc/sqlite o go-sqlite3 (CGO, Linux) |

## Arquitectura

```
guarani-markets/
├── cmd/server/          # Entrypoint
├── internal/
│   ├── amm/             # x*y=k AMM — cálculo de odds y quotes
│   ├── bet/             # Colocación de apuestas (atómica)
│   ├── ledger/          # Ledger append-only
│   ├── market/          # Mercados y snapshots
│   ├── resolution/      # Resolución y payouts
│   ├── account/         # Cuentas y depósitos
│   ├── audit/           # Log de auditoría inmutable
│   ├── handler/         # HTTP handlers (Fiber)
│   ├── middleware/       # Auth, rate limit, idempotency
│   ├── db/              # Conexión SQLite + migraciones
│   ├── domain/          # Tipos compartidos
│   └── testutil/        # Helpers de test (DB in-memory)
├── migrations/          # SQL migrations
├── deploy/
│   ├── oracle-cloud/    # Scripts de deploy
│   └── nginx/           # Config nginx
├── .env.example
├── Dockerfile
└── Makefile
```

## Setup rápido

```bash
# 1. Clonar y configurar
git clone <repo>
cd guarani-markets
make setup          # copia .env.example → .env, descarga deps

# 2. Editar .env
# Cambiar ADMIN_API_KEY por un valor seguro

# 3. Correr
make run
```

El servidor arranca en `http://localhost:8080`.

## Variables de entorno

| Variable | Default | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP |
| `DB_PATH` | `./data/guarani.db` | Ruta al archivo SQLite |
| `ADMIN_API_KEY` | *(vacío = dev mode)* | API key para endpoints admin |
| `CORS_ORIGINS` | `*` | Orígenes CORS permitidos |
| `DEFAULT_FEE_BPS` | `650` | Fee por defecto (6.5%) |

## API Reference

### Base URL
```
http://localhost:8080/api/v1
```

### Autenticación

- **Endpoints públicos**: sin auth
- **Endpoints de usuario**: header `X-Account-ID: <account_id>`
- **Endpoints admin**: header `Authorization: Bearer <ADMIN_API_KEY>` o `X-API-Key: <key>`

---

### Health

```
GET  /health          # Estado del servicio + métricas
GET  /ready           # Readiness probe (load balancer)
```

---

### Markets

```
GET    /markets                    # Listar mercados (query: status, limit, offset)
POST   /markets                    # Crear mercado [ADMIN]
GET    /markets/:id                # Obtener mercado
GET    /markets/:id/snapshot       # Snapshot actual (odds + pools)
GET    /markets/:id/bets           # Apuestas del mercado
POST   /markets/:id/pause          # Pausar mercado [ADMIN]
POST   /markets/:id/resume         # Reanudar mercado [ADMIN]
POST   /markets/:id/resolve        # Resolver mercado [ADMIN]
POST   /markets/:id/cancel         # Cancelar mercado [ADMIN]
```

**Crear mercado:**
```json
POST /markets
{
  "title": "¿Ganará Argentina el Mundial?",
  "description": "Mercado sobre el Mundial 2026",
  "category": "deportes",
  "initial_liquidity": 1000.0,
  "fee_bps": 650,
  "closes_at": "2026-06-15T00:00:00Z"
}
```

**Resolver mercado:**
```json
POST /markets/:id/resolve
{
  "outcome": "yes"
}
```

---

### Bets

```
POST  /bets           # Colocar apuesta
POST  /bets/quote     # Preview de quote (sin colocar)
GET   /bets/:id       # Obtener apuesta
```

**Colocar apuesta:**
```json
POST /bets
X-Idempotency-Key: <uuid>

{
  "market_id": "...",
  "account_id": "...",
  "side": "yes",
  "amount": 10.0,
  "idempotency_key": "<uuid>"
}
```

**Quote (preview):**
```json
POST /bets/quote
{
  "market_id": "...",
  "side": "yes",
  "amount": 10.0
}
```

Respuesta:
```json
{
  "side": "yes",
  "amount_in": 10000000,
  "amount_net": 9350000,
  "fee_amount": 650000,
  "shares": 93012,
  "odds_yes_bps": 5000,
  "odds_no_bps": 5000,
  "price_impact_bps": 9,
  "pool_yes_after": 499906988,
  "pool_no_after": 500093012
}
```

---

### Accounts

```
POST  /accounts                    # Crear cuenta [ADMIN]
GET   /accounts/:id                # Obtener cuenta
GET   /accounts/:id/balance        # Balance actual
POST  /accounts/:id/deposit        # Depositar fondos [ADMIN]
GET   /accounts/:id/ledger         # Historial de ledger
GET   /accounts/:id/bets           # Apuestas de la cuenta
GET   /accounts/:id/verify         # Auditar balance [ADMIN]
```

**Depositar:**
```json
POST /accounts/:id/deposit
{
  "amount": 100.0,
  "idempotency_key": "<uuid>"
}
```

---

### Polling (odds en tiempo real)

```
GET  /poll/markets/:id/odds    # Odds de un mercado (con ETag)
GET  /poll/odds                # Odds de todos los mercados abiertos
```

Usar `If-None-Match` con el ETag recibido para obtener `304 Not Modified` cuando no hay cambios.

```bash
# Primera llamada
curl -i /api/v1/poll/markets/:id/odds
# → ETag: "abc123"

# Llamadas siguientes
curl -H 'If-None-Match: "abc123"' /api/v1/poll/markets/:id/odds
# → 304 Not Modified (sin body, sin datos transferidos)
```

**Intervalo recomendado**: 2-5 segundos.

---

### Audit

```
GET  /audit/:resource_type/:resource_id    # Log de auditoría [ADMIN]
```

Ejemplo: `GET /audit/market/abc-123`

---

## AMM — x\*y=k

El AMM usa el modelo Constant Product Market Maker (CPMM):

```
pool_yes × pool_no = k  (invariante)
```

**Odds:**
```
P(YES) = pool_no  / (pool_yes + pool_no)
P(NO)  = pool_yes / (pool_yes + pool_no)
```

**Comprar YES:**
- Se inyecta `amount_net` al pool NO
- El pool YES se reduce para mantener k
- `shares = pool_yes_before - pool_yes_after`

**Fee:** Se deduce del monto bruto antes de entrar al AMM.
```
fee = amount_in × fee_bps / 10000
amount_net = amount_in - fee
```

**Payout en resolución:**
```
payout_per_share = total_pool × MICRO_UNIT / total_winning_shares
payout = shares × payout_per_share / MICRO_UNIT
```

---

## Ledger

El ledger es **append-only** — nunca se hace UPDATE ni DELETE sobre `ledger_entries`.

Tipos de entrada:

| Tipo | Dirección | Descripción |
|---|---|---|
| `deposit` | + | Depósito de fondos |
| `withdrawal` | - | Retiro de fondos |
| `bet_debit` | - | Fondos debitados al apostar |
| `bet_credit` | + | Payout al ganar |
| `fee_debit` | - | Fee cobrado al usuario |
| `fee_credit` | + | Fee acreditado a la casa |
| `refund` | + | Reembolso por mercado cancelado |

El balance se cachea en `accounts.balance` y se recalcula desde el ledger con `GET /accounts/:id/verify`.

---

## Idempotencia

Todos los endpoints POST que modifican estado aceptan:
- Header `X-Idempotency-Key` (middleware de caché HTTP)
- Campo `idempotency_key` en el body (para apuestas y depósitos)

Si se reenvía la misma key, se devuelve la respuesta original sin re-ejecutar la operación.

---

## Tests

```bash
make test           # Todos los tests
make test-race      # Con detector de race conditions
make test-cover     # Con reporte de cobertura
make test-amm       # Solo AMM
make test-ledger    # Solo ledger
make test-bet       # Solo apuestas
make test-resolution # Solo resolución
```

Los tests usan `modernc/sqlite` en memoria — no requieren CGO ni GCC.

---

## Deploy — Oracle Cloud Free Tier

### Requisitos
- Oracle Cloud Free Tier (1 OCPU ARM, 1 GB RAM, Ubuntu 22.04)
- Go 1.22+

### Deploy inicial

```bash
# 1. Subir código al servidor
scp -r ./guarani-markets ubuntu@<IP>:~/

# 2. Ejecutar script de setup
ssh ubuntu@<IP>
chmod +x ~/guarani-markets/deploy/oracle-cloud/setup.sh
~/guarani-markets/deploy/oracle-cloud/setup.sh
```

El script:
1. Instala Go y dependencias del sistema
2. Compila el binario
3. Crea usuario `guarani` sin privilegios
4. Configura systemd service con restart automático
5. Configura firewall (UFW)
6. Genera `ADMIN_API_KEY` aleatoria

### Actualizar

```bash
# Subir nuevo código
scp -r ./guarani-markets ubuntu@<IP>:~/

# Actualizar (zero-downtime)
ssh ubuntu@<IP>
~/guarani-markets/deploy/oracle-cloud/update.sh
```

### Logs

```bash
sudo journalctl -u guarani-markets -f
tail -f /opt/guarani/logs/app.log
```

### Nginx (opcional, para HTTPS)

```bash
sudo apt install nginx certbot python3-certbot-nginx
sudo cp deploy/nginx/guarani-markets.conf /etc/nginx/sites-available/
sudo ln -s /etc/nginx/sites-available/guarani-markets.conf /etc/nginx/sites-enabled/
sudo certbot --nginx -d yourdomain.com
sudo nginx -t && sudo systemctl reload nginx
```

---

## Docker

```bash
# Build
make docker-build

# Run
ADMIN_API_KEY=your-key make docker-run
```

---

## Producción — Checklist

- [ ] Cambiar `ADMIN_API_KEY` por un valor seguro (`openssl rand -hex 32`)
- [ ] Configurar `CORS_ORIGINS` con el dominio real
- [ ] Configurar backups automáticos de SQLite (`make db-backup`)
- [ ] Configurar Nginx + HTTPS con certbot
- [ ] Monitorear logs con `journalctl`
- [ ] Configurar alertas de disco (SQLite crece con el tiempo)
- [ ] Revisar `GET /accounts/:id/verify` periódicamente para auditar balances

---

## Unidades monetarias

Todos los montos se almacenan como **micro-unidades** (enteros):
```
1 unidad = 1_000_000 micro-unidades
```

Esto evita errores de punto flotante en operaciones financieras.

La API acepta y devuelve valores en unidades base (float64) en los endpoints, pero internamente todo es entero.
