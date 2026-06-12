# coaktiva-leads

Go-based Lead & WhatsApp Operations Core for Coaktiva/CobroAmigo campaigns.

This service manages the operational path from imported or campaign-generated leads to WhatsApp intake, lead qualification, review task creation, outbound job logging, and human handoff.

## Status

Early MVP.

The first goal is a local, dry-run-safe vertical slice:

```txt
canonical CSV import
→ lead/contact normalization
→ dry-run WhatsApp template outreach
→ simulated WhatsApp inbound message
→ deterministic intent classification
→ dry-run outbound response
→ review task
→ audit log
```

## Product Boundary

This is not the old n8n debt collection workflow.

This product is for commercial lead intake and free evaluation routing. It does not calculate debt, promise discounts, process legal documents, process payment receipts, upload files to Drive, or send payment instructions.

Campaign setup in Meta, Google Ads, or TikTok happens outside this service. This service receives leads/messages and manages the operational follow-up.

## Core Capabilities

MVP scope:

* canonical CSV lead import
* phone and email normalization
* lead/contact deduplication
* SQLite persistence
* WhatsApp webhook verification
* simplified local WhatsApp inbound simulation
* deterministic intent classification
* dry-run WhatsApp text sending
* dry-run WhatsApp template sending
* outbound job logging
* human review task creation
* audit event logging
* JSON admin endpoints
* local tests

## Architecture Docs

Read these before making implementation changes:

```txt
AGENTS.md
docs/MVP_SPEC.md
docs/ARCHITECTURE.md
docs/MODELS.md
```

`AGENTS.md` defines how coding agents should work in this repo.

## Requirements

* Go 1.22+
* SQLite
* local `.env`

## Local Setup

Clone the repo:

```bash
git clone git@github.com:<owner>/coaktiva-leads.git
cd coaktiva-leads
```

Copy the environment file:

```bash
cp .env.example .env
```

Run the server:

```bash
go run ./cmd/server
```

Run tests:

```bash
go test ./...
```

## Environment

Default local mode should be safe:

```env
APP_ENV=local
PORT=8080
BASE_URL=http://localhost:8080
DRY_RUN=true

DB_PATH=./data/app.db
UPLOAD_DIR=./data/uploads

ADMIN_API_KEY=change-me

WHATSAPP_VERIFY_TOKEN=change-me
WHATSAPP_ACCESS_TOKEN=
WHATSAPP_PHONE_NUMBER_ID=
WHATSAPP_API_VERSION=v20.0

LLM_ENABLED=false
OPENAI_API_KEY=

HUMAN_HANDOFF_PHONE=
HUMAN_REVIEW_EMAIL=
```

When `DRY_RUN=true`, the app must not send real WhatsApp messages, template messages, emails, uploads, or external LLM calls.

## Health Check

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok"
}
```

## Admin Authentication

Admin endpoints require:

```txt
Authorization: Bearer <ADMIN_API_KEY>
```

Example:

```bash
curl http://localhost:8080/admin/leads \
  -H "Authorization: Bearer change-me"
```

## Demo: Import Leads

The CSV shown here is the canonical normalized import format for the app. Raw business files should be converted into this shape before entering the core import service.

Sample CSV:

```csv
Nombre,Telefono,Email,Fuente,Campaña
Maria,+593991234567,maria@example.com,meta,junio-consulta
```

Raw Ximena XLSX source is a future source-specific adapter, not the core import model:

```txt
Hoja1: Nombre, Cedula, TELEFONOS, CALIFICACION
Hoja2: Nombre, Cedula, CORREO
join key: Cedula
```

That adapter should later emit canonical `LeadImportRow` values. Raw XLSX fields such as `Cedula`, `CALIFICACION`, `TELEFONOS`, and `CORREO` should not leak as core lead/contact concepts.

Request:

```bash
curl -X POST http://localhost:8080/admin/import/leads \
  -H "Authorization: Bearer change-me" \
  -F "file=@testdata/leads.csv"
```

Expected behavior:

* creates an import batch
* normalizes phone and email
* creates or updates lead
* creates lead contacts
* skips invalid rows with reasons
* writes audit events
* returns an import summary

## Demo: Dry-Run Template Outreach

```bash
curl -X POST http://localhost:8080/admin/campaigns/outreach/dry-run \
  -H "Authorization: Bearer change-me" \
  -H "Content-Type: application/json" \
  -d '{
    "campaign": "junio-consulta",
    "source": "meta",
    "template_name": "evaluacion_gratuita_intro",
    "limit": 50
  }'
```

Expected behavior:

* selects eligible leads
* skips invalid or opted-out contacts
* creates outbound WhatsApp template jobs
* executes through dry-run adapter
* writes audit events
* returns a summary

## Demo: Simulate WhatsApp Inbound

```bash
curl -X POST http://localhost:8080/webhooks/whatsapp \
  -H "Content-Type: application/json" \
  -d '{
    "from": "+593991234567",
    "text": "Hola, quiero una evaluación gratuita para negociar una deuda"
  }'
```

Expected behavior:

* finds or creates lead by phone
* creates conversation if missing
* saves inbound message
* classifies intent
* updates lead status
* creates outbound response job
* dry-run logs the WhatsApp response
* creates review task when needed
* writes audit events

## WhatsApp Webhook Verification

Meta webhook verification uses:

```txt
GET /webhooks/whatsapp
```

Expected query params:

```txt
hub.mode
hub.verify_token
hub.challenge
```

If `hub.verify_token` matches `WHATSAPP_VERIFY_TOKEN`, the endpoint returns `hub.challenge`.

## Public Endpoints

```txt
GET  /health
GET  /webhooks/whatsapp
POST /webhooks/whatsapp
```

## Admin Endpoints

```txt
POST /admin/import/leads
GET  /admin/leads
GET  /admin/conversations
GET  /admin/review-tasks
POST /admin/review-tasks/{id}/resolve
POST /admin/campaigns/outreach/dry-run
POST /admin/jobs/run-once
```

## Agent Behavior

The WhatsApp assistant is a commercial intake assistant for legal/financial advisory around debt negotiation.

It may:

* greet naturally
* explain the free evaluation
* ask what situation the lead wants to review
* collect missing contact information when needed
* classify high-level intent
* escalate to a human advisor

It must not:

* act as a debt collector
* threaten users
* promise debt cancellation
* promise discounts
* promise credit bureau improvement
* guarantee legal outcomes
* invent timelines
* provide final legal advice
* continue outreach after opt-out

## Initial Intake Message

```txt
Hola, gracias por escribirnos. Somos un equipo de asesoría legal y financiera para negociación de cartera. Podemos ayudarte con una evaluación gratuita de tu caso. Para orientarte mejor, ¿me cuentas brevemente qué tipo de deuda o dificultad financiera quieres revisar?
```

## Development Rules

Before editing:

```bash
git status --short
```

After editing:

```bash
git status --short
git diff --stat
```

Run tests after code changes:

```bash
go test ./...
```

Do not commit by default.

If a commit is appropriate, use Conventional Commits:

```bash
git add <files>
git commit -m "feat(scope): description"
```

## Safety

Do not commit:

* `.env`
* SQLite databases
* uploaded files
* credentials
* access tokens
* generated secrets
* local logs

The local MVP must remain safe to run without real external credentials.
