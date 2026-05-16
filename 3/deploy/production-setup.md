# Production Setup — Guarani Markets

## Oracle Cloud Free Tier (recomendado)

### Instancia recomendada
- **Shape**: VM.Standard.A1.Flex (ARM64) — 1 OCPU, 1 GB RAM — **GRATIS**
- **OS**: Ubuntu 22.04 LTS
- **Storage**: 50 GB boot volume (incluido gratis)

### Puertos a abrir en Security List
| Puerto | Protocolo | Descripción |
|--------|-----------|-------------|
| 22 | TCP | SSH |
| 80 | TCP | HTTP (redirect a HTTPS) |
| 443 | TCP | HTTPS (con Nginx) |
| 8080 | TCP | App directa (sin Nginx) |

---

## Deploy paso a paso

### 1. Preparar servidor

```bash
# Conectar al servidor
ssh ubuntu@<IP_ORACLE>

# Actualizar sistema
sudo apt update && sudo apt upgrade -y
```

### 2. Subir código

```bash
# Desde tu máquina local
scp -r ./guarani-markets ubuntu@<IP>:~/
```

### 3. Ejecutar setup

```bash
ssh ubuntu@<IP>
chmod +x ~/guarani-markets/deploy/oracle-cloud/setup.sh
sudo ~/guarani-markets/deploy/oracle-cloud/setup.sh
```

El script genera una `ADMIN_API_KEY` aleatoria. **Guardarla**.

### 4. Verificar

```bash
curl http://<IP>:8080/api/v1/health
```

Respuesta esperada:
```json
{
  "status": "ok",
  "service": "guarani-markets",
  "version": "1.0.0"
}
```

---

## Configuración de producción

### /opt/guarani/.env

```env
PORT=8080
DB_PATH=/opt/guarani/data/guarani.db
ADMIN_API_KEY=<generado-por-setup.sh>
CORS_ORIGINS=https://tudominio.com
DEFAULT_FEE_BPS=650
```

### Permisos del archivo .env

```bash
sudo chmod 600 /opt/guarani/.env
sudo chown guarani:guarani /opt/guarani/.env
```

---

## Nginx + HTTPS

```bash
# Instalar Nginx y Certbot
sudo apt install -y nginx certbot python3-certbot-nginx

# Copiar config
sudo cp ~/guarani-markets/deploy/nginx/guarani-markets.conf \
    /etc/nginx/sites-available/guarani-markets

# Editar el dominio en el archivo
sudo nano /etc/nginx/sites-available/guarani-markets
# Cambiar: server_name your-domain.com;

# Activar
sudo ln -s /etc/nginx/sites-available/guarani-markets \
    /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# SSL con Let's Encrypt
sudo certbot --nginx -d tudominio.com
```

---

## Backups automáticos

Agregar al crontab del usuario `guarani`:

```bash
sudo crontab -u guarani -e
```

```cron
# Backup diario a las 3 AM
0 3 * * * sqlite3 /opt/guarani/data/guarani.db \
    ".backup /opt/guarani/backups/guarani-$(date +\%Y\%m\%d).db"

# Limpiar backups de más de 30 días
0 4 * * * find /opt/guarani/backups -name "*.db" -mtime +30 -delete
```

---

## Monitoreo

### Logs en tiempo real

```bash
sudo journalctl -u guarani-markets -f
```

### Estado del servicio

```bash
sudo systemctl status guarani-markets
```

### Métricas de la app

```bash
curl -H "Authorization: Bearer <ADMIN_API_KEY>" \
    http://localhost:8080/api/v1/health
```

### Auditar balance de una cuenta

```bash
curl -H "Authorization: Bearer <ADMIN_API_KEY>" \
    http://localhost:8080/api/v1/accounts/<account_id>/verify
```

---

## Gestión del servicio

```bash
# Reiniciar
sudo systemctl restart guarani-markets

# Detener
sudo systemctl stop guarani-markets

# Ver logs de errores
tail -f /opt/guarani/logs/error.log

# Actualizar binario
~/guarani-markets/deploy/oracle-cloud/update.sh
```

---

## Límites de recursos (Oracle Free Tier)

El servicio está configurado para operar dentro de:
- **RAM**: máx 512 MB (de 1 GB disponible)
- **CPU**: máx 80% de 1 OCPU
- **Disco**: SQLite crece ~1 MB por cada ~10,000 apuestas

### Optimizaciones SQLite aplicadas

| PRAGMA | Valor | Efecto |
|--------|-------|--------|
| `journal_mode` | WAL | Lecturas concurrentes sin bloquear escrituras |
| `synchronous` | NORMAL | Balance entre durabilidad y velocidad |
| `cache_size` | -32000 | 32 MB de caché en RAM |
| `temp_store` | MEMORY | Tablas temporales en RAM |
| `mmap_size` | 256 MB | Acceso a DB via memory-mapped I/O |
| `busy_timeout` | 5000 ms | Espera hasta 5s antes de retornar BUSY |

---

## Seguridad en producción

1. **ADMIN_API_KEY**: mínimo 32 caracteres aleatorios
2. **Firewall**: solo puertos 22, 80, 443 expuestos públicamente
3. **Usuario sin privilegios**: el proceso corre como `guarani` (no root)
4. **Systemd hardening**: `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem`
5. **HTTPS**: obligatorio en producción (certbot + nginx)
6. **Rate limiting**: 200 req/min por IP (configurable)

---

## Troubleshooting

### El servicio no arranca

```bash
sudo journalctl -u guarani-markets -n 50
# Verificar permisos del directorio de datos
ls -la /opt/guarani/data/
```

### Error "database is locked"

SQLite WAL con `busy_timeout=5000` debería manejar esto automáticamente.
Si persiste, verificar que no haya múltiples instancias corriendo:

```bash
ps aux | grep guarani-markets
```

### Balance incorrecto

```bash
curl -H "Authorization: Bearer <KEY>" \
    http://localhost:8080/api/v1/accounts/<id>/verify
```

Si `match=false`, hay una discrepancia entre el ledger y el caché.
Esto no debería ocurrir — reportar como bug crítico.
