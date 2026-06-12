# ARCHITECTURE.md

# Coaktiva Leads Architecture

## Overview

`coaktiva-leads` is a small Go service for commercial lead intake and WhatsApp operations.

The system should be boring, explicit, auditable, and easy to run locally.

It is designed around a simple principle:

```txt
the database records business state;
services decide state transitions;
adapters perform optional external side effects;
dry-run mode records what would have happened.
```

## System Context

External systems:

```txt
canonical CSV / manual base
Meta Ads / Google Ads / TikTok Ads
WhatsApp Cloud API
optional LLM
optional human advisor
```

Internal system:

```txt
HTTP API
→ intake services
→ SQLite store
→ decision engine
→ outbound jobs
→ dry-run or real adapters
→ audit log
```

## Core Flow

### Import Flow

```txt
canonical CSV or source adapter
→ admin import endpoint
→ parse into canonical LeadImportRow values
→ normalize phone/email
→ create import batch
→ create/update lead
→ create lead contacts
→ audit events
→ import summary
```

### WhatsApp Inbound Flow

```txt
WhatsApp webhook
→ parse provider payload or simplified local payload
→ normalize sender phone
→ find/create lead by contact
→ find/create conversation
→ save inbound message
→ classify intent
→ decide action
→ update lead/conversation
→ create outbound job
→ dry-run or send WhatsApp response
→ create review task if needed
→ audit events
```

### Template Outreach Flow

```txt
admin dry-run outreach request
→ select eligible leads
→ skip invalid/opt-out leads
→ load template config
→ create outbound template jobs
→ execute dry-run WhatsApp adapter
→ update lead last_contacted_at
→ audit events
→ outreach summary
```

## Design Principles

Prefer:

* local-first development
* SQLite for operational state
* explicit SQL
* deterministic business logic
* small vertical slices
* adapter boundaries for external systems
* dry-run safety
* auditability
* tests over manual confidence

Avoid:

* n8n-style hidden state
* LLM-owned state transitions
* hardcoded credentials
* hardcoded business IDs
* premature dashboards
* distributed architecture
* unnecessary queues
* unnecessary ORMs

## Package Layout

Initial structure:

```txt
cmd/server/
internal/config/
internal/store/
internal/intake/
internal/whatsapp/
internal/admin/
internal/httpapi/
config/
docs/
testdata/
data/
```

### `cmd/server`

Owns process bootstrapping.

Responsibilities:

* load config
* initialize logger
* open SQLite database
* run migrations
* construct services
* construct HTTP routes
* start server

Should contain minimal business logic.

### `internal/config`

Owns environment config.

Responsibilities:

* read environment variables
* apply safe defaults
* validate required values
* expose typed config

Must not expose secrets through logs or HTTP.

### `internal/store`

Owns SQLite persistence.

Responsibilities:

* migrations
* SQL queries
* transactions
* persistence models
* repository-style methods when useful

Use explicit SQL.

Avoid hiding business logic inside database helpers.

### `internal/intake`

Owns lead intake behavior.

Responsibilities:

* canonical lead import service
* source-specific import adapters
* inbound message service
* deterministic classifier
* decision service
* state transitions
* review task creation
* outbound job creation
* audit event creation

This is where most business logic belongs.

The core import service operates on canonical `LeadImportRow` values. The canonical CSV parser is one adapter into that shape. Ximena's current raw XLSX file is a future source-specific adapter:

```txt
Hoja1: Nombre, Cedula, TELEFONOS, CALIFICACION
Hoja2: Nombre, Cedula, CORREO
join key: Cedula
```

That XLSX adapter should join rows by `Cedula` and emit canonical `LeadImportRow` records before core import. Raw fields such as `Cedula`, `CALIFICACION`, `TELEFONOS`, and `CORREO` should stay at the adapter edge and not become core product model concepts.

### `internal/whatsapp`

Owns WhatsApp adapter boundary.

Responsibilities:

* WhatsApp client interface
* dry-run client
* Cloud API client
* webhook parsing helpers
* template send payload construction

The rest of the app should depend on the `WhatsAppClient` interface, not directly on HTTP calls to Meta.

### `internal/admin`

Owns admin handlers.

Responsibilities:

* import endpoint
* list leads
* list conversations
* list review tasks
* resolve review task
* dry-run outreach endpoint
* run jobs once endpoint

Admin handlers must require API key middleware.

### `internal/httpapi`

Owns shared HTTP concerns.

Responsibilities:

* route registration
* middleware
* JSON helpers
* error responses
* request IDs if needed

## Dependency Direction

Allowed dependency direction:

```txt
cmd/server
→ internal/httpapi
→ internal/admin
→ internal/intake
→ internal/store
→ internal/whatsapp interfaces
```

Avoid package cycles.

Business logic should not depend on HTTP request types.

Store code should not depend on HTTP handlers.

Adapters should not own business decisions.

## State Ownership

### Backend owns

* lead status
* conversation state
* allowed actions
* opt-out handling
* review task creation
* outbound job creation
* audit events
* idempotency

### LLM may assist with

* classification
* draft response
* summarization

### LLM must not own

* final state transition
* opt-out decision
* outbound side effects
* legal/commercial guarantees
* review task bypassing

## Dry-Run Architecture

Dry-run is not a mock. It is an operational mode.

When `DRY_RUN=true`:

```txt
services still create outbound jobs
services still write audit events
adapters log what would have happened
no real WhatsApp/email/upload/LLM side effect occurs
```

This allows demos without credentials and prevents accidental production sends.

## Outbound Job Pattern

All outbound side effects should pass through `outbound_jobs`.

Examples:

```txt
whatsapp_text
whatsapp_template
email
```

Initial MVP can execute jobs immediately after creation.

Later, the system may add scheduled workers.

The MVP should not require a background queue to work.

## Idempotency

Inbound messages should be idempotent when a provider message ID exists.

Use:

```txt
UNIQUE(channel, provider_message_id)
```

Outbound jobs should use idempotency keys.

Use:

```txt
UNIQUE(idempotency_key)
```

Do not send duplicate messages when the same job is retried.

## Admin Auth

Admin endpoints require:

```txt
Authorization: Bearer <ADMIN_API_KEY>
```

Public endpoints:

```txt
GET /health
GET /webhooks/whatsapp
POST /webhooks/whatsapp
```

Admin endpoints:

```txt
POST /admin/import/leads
GET  /admin/leads
GET  /admin/conversations
GET  /admin/review-tasks
POST /admin/review-tasks/{id}/resolve
POST /admin/campaigns/outreach/dry-run
POST /admin/jobs/run-once
```

## Error Handling

Return structured JSON errors for API endpoints:

```json
{
  "error": {
    "code": "invalid_request",
    "message": "missing required field: from"
  }
}
```

Use wrapped Go errors internally.

Do not leak secrets or raw credentials in error messages.

## Logging

Use `slog`.

Log:

* app startup
* migration status
* import summaries
* inbound webhook received
* outbound job created
* dry-run sends
* review task creation
* failures

Avoid logging unnecessary personal data.

Never log access tokens or API keys.

## Config Files

Use config files for business-controlled text and templates:

```txt
config/business.yaml
config/agent_policy.yaml
config/templates.yaml
```

Code should not hardcode campaign copy or legal copy.

## Migration Strategy

Use SQLite migrations.

For MVP, migrations may be embedded and applied on startup.

Migrations should be deterministic and safe to rerun.

Use a migrations table if implementing multiple versions.

## Testing Architecture

Use unit tests for pure logic.

Use `httptest` for handlers.

Use temporary SQLite databases for store tests.

Use fake or dry-run adapters for WhatsApp.

No test should call external networks.

## Deployment Assumption

MVP target is local/demo first.

The system should later be deployable to a small VPS, Railway, Fly.io, Render, or similar.

Do not optimize prematurely for Kubernetes, distributed queues, or multi-region systems.

## Future Extensions

Possible later additions:

* real WhatsApp Cloud API send
* approved template registry sync
* appointment scheduling
* simple web admin UI
* LLM classifier/drafter
* Google Sheets import adapter
* Google Drive storage adapter
* email notifications
* richer lead scoring
* campaign analytics
* role-based users

These are not required for the MVP unless explicitly prioritized.
