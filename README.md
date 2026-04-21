# NOVA

> **N**uevo **O**perador **V**irtual **A**utónomo

NOVA es la asistente IA personal de [Julian Becerra](https://julianbecerra.netlify.app) — un agente autónomo que investiga empresas, redacta emails de prospección personalizados y gestiona la cola de leads comerciales para una agencia de desarrollo de software unipersonal.

Inspirada en JARVIS, FRIDAY y el resto del universo de asistentes IA, pero sin el hardware de Iron Man.

## Qué hace NOVA

```
1. Recibe un Excel de empresas objetivo
   ↓
2. Visita cada web y extrae señales comerciales
   ↓
3. Redacta un email personalizado con IA (Claude)
   ↓
4. Deja el email en cola para que Julian lo apruebe
   ↓
5. Envía automáticamente los aprobados (con rate limit)
   ↓
6. Registra respuestas como leads calificados
```

## Stack técnico

- **Go 1.26** + Chi router + CORS
- **PostgreSQL** (Neon) con pgx/v5
- **Claude** (Anthropic API) con prompt caching — ahorro ~90% en tokens
- **Resend** para envío de emails
- **Docker** para Postgres local en desarrollo

## Estructura

```
nova/
├── cmd/api/              # Entry point
├── internal/
│   ├── config/           # Env loading
│   ├── db/               # pgx pool + queries
│   ├── agent/            # El cerebro de NOVA
│   │   ├── claude.go     # Cliente Claude con caching
│   │   ├── researcher.go # Lee webs y extrae señales
│   │   └── writer.go     # Redacta emails personalizados
│   ├── email/            # Envío Resend
│   ├── handlers/         # REST endpoints
│   └── server/           # Router + middleware
├── migrations/           # Schema Postgres
├── empresas-ejemplo.csv  # Datos de prueba
├── docker-compose.yml    # Postgres local
└── Dockerfile            # Build productivo
```

## Arranque

### 1. Configurar

```bash
cp .env.example .env
```

Llenar:
- `DATABASE_URL` — connection string de [Neon](https://neon.tech) (gratis)
- `ANTHROPIC_API_KEY` — de [console.anthropic.com](https://console.anthropic.com)
- `RESEND_API_KEY` — de [resend.com](https://resend.com) (3.000 emails/mes gratis)
- `FROM_EMAIL` — email verificado en Resend
- `WEBHOOK_SECRET` — string aleatorio para proteger el webhook

### 2. Base de datos

**Opción A — Neon cloud (recomendada):**
1. Crear proyecto en Neon
2. Pegar `migrations/001_init.sql` en el SQL Editor y ejecutar

**Opción B — Postgres local con Docker:**
```bash
docker compose up -d postgres
```

### 3. Correr

```bash
go mod tidy
go run ./cmd/api
```

Verificar:
```bash
curl http://localhost:8080/health
```

## API

### Empresas
| Método | Ruta | Descripción |
|---|---|---|
| `POST` | `/api/v1/companies` | Crear empresa |
| `GET` | `/api/v1/companies` | Listar |
| `GET` | `/api/v1/companies/{id}` | Detalle + research |
| `POST` | `/api/v1/companies/import` | Importar CSV |
| `POST` | `/api/v1/companies/{id}/draft-email` | **NOVA investiga y redacta** |

### Emails
| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/emails/pending` | Cola de aprobación |
| `POST` | `/api/v1/emails/{id}/approve` | Aprobar |
| `POST` | `/api/v1/emails/{id}/reject` | Rechazar |
| `POST` | `/api/v1/emails/send-approved` | Enviar batch |

### Leads
| Método | Ruta | Descripción |
|---|---|---|
| `GET` | `/api/v1/leads` | Ver leads recibidos |
| `POST` | `/api/v1/webhooks/quote-form` | Webhook del formulario /cotizar |

## Flujo típico

```bash
# Importar empresas
curl -X POST http://localhost:8080/api/v1/companies/import \
  -F "file=@empresas-ejemplo.csv"

# Pedirle a NOVA que prepare un email
curl -X POST http://localhost:8080/api/v1/companies/1/draft-email

# Ver la cola de aprobación
curl http://localhost:8080/api/v1/emails/pending

# Aprobar un email
curl -X POST http://localhost:8080/api/v1/emails/1/approve \
  -H "Content-Type: application/json" \
  -d '{"subject":"Nuevo asunto","body":"Cuerpo editado"}'

# Enviar aprobados (batch de máximo 5)
curl -X POST "http://localhost:8080/api/v1/emails/send-approved?max=5"
```

## Formato del CSV

```csv
name,website,email,phone,city,industry,notes
Empresa ABC,https://empresa.com,contacto@empresa.com,+573001234567,Bucaramanga,retail,
```

Columnas alternativas aceptadas (case insensitive): `nombre`, `web`, `url`, `correo`, `telefono`, `ciudad`, `industria`, `sector`, `notas`.

## Roadmap

- [x] Core del agente: research + writer + approval queue + send
- [x] Webhook para formulario `/cotizar`
- [x] Prompt caching en Claude
- [ ] Scheduler automático (cron interno)
- [ ] App Android Flutter (control remoto de NOVA)
- [ ] RAG con pgvector para aprender de emails exitosos
- [ ] Webhook de replies desde Resend (clasificación automática)
- [ ] Deploy productivo (Cloud Run / VPS)

## Licencia

Código abierto bajo licencia MIT. Construido con café en Bucaramanga, Colombia.
