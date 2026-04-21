# Empezar aquí con NOVA

Hola. NOVA es tu agente personal — esta carpeta es NOVA.

No es "el backend que alimenta al agente". Es el agente mismo: un programa Go que razona, investiga webs, redacta emails con IA y los envía cuando tú apruebes. Cuando venga la app Android, será solo un control remoto que habla con NOVA vía REST.

## Qué hace NOVA (flujo completo)

```
1. Le das un Excel con empresas
   ↓
2. NOVA investiga cada web (lee el sitio + extrae señales)
   ↓
3. NOVA redacta un email personalizado con Claude
   ↓
4. Tú lo apruebas (o editas o rechazas) desde la app móvil / web
   ↓
5. NOVA lo envía automáticamente desde tu email
   ↓
6. Cuando alguien responde, cae como "lead" que tú cierras
```

## Estado actual (2026-04-20)

- Código completo y compilando
- Base de datos diseñada (schema listo en `migrations/001_init.sql`)
- 9 endpoints REST listos
- Prompt caching activo (reduce costo de Claude 90%)
- CORS configurado para tu portafolio en Netlify

## Lo que falta para que NOVA despierte

### Gratis
1. **Neon Postgres** — https://neon.tech
   - Cuenta gratis, genera connection string
   - En el SQL Editor de Neon, pega `migrations/001_init.sql` y ejecuta

2. **Resend** — https://resend.com
   - 3.000 emails/mes gratis
   - Para enviar a otros dominios necesitas verificar dominio propio
   - Mientras tanto puedes enviar al sandbox o a tu propio email

### Pago (mínimo)
3. **Claude API** — https://console.anthropic.com
   - ~$10 USD iniciales (40.000 COP aprox)
   - Con eso NOVA procesa ~1.000-2.000 empresas y redacta otros tantos emails
   - Solo lo activas cuando quieras correr a NOVA en serio

## Cómo despertar a NOVA

```bash
cd C:\Users\becer\OneDrive\Escritorio\nova
cp .env.example .env
# editar .env con las 3 claves
go run ./cmd/api
```

Si NOVA arranca bien verás:
```json
{"level":"INFO","msg":"listening","addr":":8080","env":"development"}
```

Probar:
```bash
curl http://localhost:8080/health
```

## Probar con datos de ejemplo

Archivo `empresas-ejemplo.csv` incluido con 5 empresas ficticias.

```bash
# Importar
curl -X POST http://localhost:8080/api/v1/companies/import \
  -F "file=@empresas-ejemplo.csv"

# NOVA investiga y redacta para la empresa #1
curl -X POST http://localhost:8080/api/v1/companies/1/draft-email

# Ver cola pendiente
curl http://localhost:8080/api/v1/emails/pending
```

## Cuando llegue el Excel real

1. Asegúrate que tenga columnas: `name,website,email,phone,city,industry,notes`
2. Guárdalo como CSV (Excel → Guardar como → CSV UTF-8)
3. Súbelo con el curl de arriba

## Siguientes fases

- **App Android Flutter** — control remoto para aprobar desde móvil
- **Scheduler** — NOVA manda X emails/hora automático
- **Memoria RAG** — NOVA aprende de tus correcciones con pgvector
- **Webhook de replies** — clasifica respuestas positivas/negativas
- **Deploy a la nube** — NOVA despierta 24/7
