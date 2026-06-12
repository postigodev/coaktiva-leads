# MVP_SPEC.md

# Coaktiva Leads MVP Spec

## Product Summary

`coaktiva-leads` is a Go-based Lead & WhatsApp Operations Core for Coaktiva/CobroAmigo campaigns.

The MVP manages the operational path from imported or campaign-generated leads to WhatsApp intake, qualification, review task creation, and human handoff.

The system must run locally in dry-run mode without real external credentials.

Core flow:

```txt
canonical CSV / manual import / campaign source
→ lead and contact normalization
→ WhatsApp template outreach or inbound message
→ conversation state machine
→ deterministic intent classification
→ dry-run-safe outbound actions
→ human review task
→ audit log
```

## Product Positioning

This is not a visual automation workflow.

This is not an n8n rewrite.

This is not the old CONAFIPS/COOPERA debt collection flow.

This is a small operational product for commercial lead intake and follow-up.

## MVP Goals

The MVP must support:

1. loading config from environment variables
2. running safely with `DRY_RUN=true`
3. SQLite migrations
4. lead/contact storage
5. canonical CSV lead import
6. phone and email normalization
7. lead/contact deduplication
8. WhatsApp webhook verification
9. simplified WhatsApp inbound message simulation
10. deterministic intent classification
11. dry-run WhatsApp text sending
12. dry-run WhatsApp template sending
13. outbound job logging
14. review task creation
15. audit event logging
16. JSON admin endpoints
17. tests for core behavior
18. README demo commands

## Non-Goals

The MVP must not implement:

* old n8n workflow reconstruction
* CONAFIPS/COOPERA debt collection logic
* payment instructions
* debt amount calculation
* comprobante processing
* bank certificate processing
* Google Drive uploads
* Gmail send-and-wait approvals
* legal document automation
* dashboard UI
* Meta Ads Manager integration
* Google Ads Manager integration
* TikTok Ads Manager integration
* production scheduling automation
* multi-tenant SaaS architecture

Campaigns may be represented as metadata, but ad platform management happens outside this system.

## Stack

Initial stack:

* Go
* SQLite
* `net/http`
* `database/sql`
* explicit SQL migrations
* `.env`
* canonical CSV import
* structured logging with `slog`
* standard Go tests
* `httptest` for HTTP handlers

Prefer Go standard library first.

Avoid frameworks unless there is a concrete need.

## Environment Variables

Required local variables:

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

## Required Files

Initial expected structure:

```txt
coaktiva-leads/
├── cmd/server/main.go
├── internal/config/
├── internal/store/
├── internal/intake/
├── internal/whatsapp/
├── internal/admin/
├── internal/httpapi/
├── config/
│   ├── business.yaml
│   ├── agent_policy.yaml
│   └── templates.yaml
├── docs/
│   ├── MVP_SPEC.md
│   ├── ARCHITECTURE.md
│   └── MODELS.md
├── testdata/
│   ├── leads.csv
│   └── whatsapp_inbound.json
├── data/
├── .env.example
├── .gitignore
├── AGENTS.md
└── README.md
```

Do not create empty packages unless they are used by the current vertical slice.

## Core Entities

The MVP includes:

* leads
* lead_contacts
* import_batches
* conversations
* messages
* outbound_jobs
* review_tasks
* audit_events

A lead is not the same as a phone number. A lead may have multiple phones or emails.

## Lead Statuses

Supported lead statuses:

```txt
new
contacted
qualified
appointment_requested
waiting_human
closed
not_interested
error
```

## Conversation States

Supported conversation states:

```txt
new_lead
greeted
asked_need
qualified
asked_appointment
waiting_human
closed
error
```

## Intentions

Supported deterministic intentions:

```txt
evaluacion_gratuita
negociar_deuda
hablar_con_asesor
consulta_requisitos
agendar_cita
no_interesado
otro
```

## Actions

Supported backend actions:

```txt
send_greeting
ask_need
offer_free_evaluation
collect_contact_info
send_template
create_human_handoff
create_appointment_review
mark_not_interested
close_conversation
none
```

## Deterministic Intent Rules

Initial Spanish rules:

```txt
"quiero evaluación", "evaluación gratis", "evaluacion gratis", "cita"
→ evaluacion_gratuita / agendar_cita

"tengo deuda", "debo", "banco", "cooperativa", "cartera"
→ negociar_deuda

"asesor", "persona", "llamada", "abogado"
→ hablar_con_asesor

"requisitos", "documentos", "qué necesito", "que necesito"
→ consulta_requisitos

"no me interesa", "no escribir", "stop", "baja", "cancelar"
→ no_interesado
```

If no rule matches, classify as `otro`.

## Agent Policy

The assistant is a commercial intake assistant for legal/financial advisory around debt negotiation.

It should:

* greet naturally
* explain that the business offers legal/financial advisory for debt negotiation
* offer a free evaluation
* ask what situation the person wants to review
* collect missing name, phone, or email only when needed
* qualify the case at a high level
* escalate risky or unclear cases to a human advisor
* respect opt-out messages immediately

It must not:

* act as a debt collector
* threaten users
* promise debt cancellation
* promise discounts
* promise credit bureau improvement
* guarantee legal outcomes
* invent timelines
* invent requirements
* provide final legal advice
* continue outreach after opt-out

Initial message:

```txt
Hola, gracias por escribirnos. Somos un equipo de asesoría legal y financiera para negociación de cartera. Podemos ayudarte con una evaluación gratuita de tu caso. Para orientarte mejor, ¿me cuentas brevemente qué tipo de deuda o dificultad financiera quieres revisar?
```

## WhatsApp Requirements

The MVP must support a WhatsApp adapter interface:

```go
type WhatsAppClient interface {
    SendText(ctx context.Context, to string, body string) error
    SendTemplate(ctx context.Context, to string, templateName string, params []string) error
}
```

Required implementations:

* `DryRunWhatsAppClient`
* `CloudWhatsAppClient` may be stubbed or implemented behind config

When `DRY_RUN=true`, WhatsApp sends must not call external APIs.

All outbound WhatsApp actions must create:

* outbound job
* audit event
* log entry

## WhatsApp Template Outreach

Because the business already has Meta/WhatsApp template capability, the MVP must support dry-run template outreach.

This does not mean managing Meta Ads inside the app.

It means the system can select imported leads and create WhatsApp template jobs.

Template names, language, body preview, and variables must come from config.

Example config:

```yaml
whatsapp_templates:
  evaluacion_gratuita_intro:
    provider_name: evaluacion_gratuita_intro
    language: es
    category: marketing
    description: Primer contacto para evaluación gratuita desde campaña.
    variables:
      - name
    dry_run_body: "Hola {{name}}, somos Coaktiva. Podemos ayudarte con una evaluación gratuita de tu caso. Responde a este mensaje para orientarte."
```

Do not hardcode template names or copy in Go code.

## HTTP Endpoints

### Public

```txt
GET  /health
GET  /webhooks/whatsapp
POST /webhooks/whatsapp
```

### Admin

Admin endpoints require:

```txt
Authorization: Bearer <ADMIN_API_KEY>
```

Endpoints:

```txt
POST /admin/import/leads
GET  /admin/leads
GET  /admin/conversations
GET  /admin/review-tasks
POST /admin/review-tasks/{id}/resolve
POST /admin/campaigns/outreach/dry-run
POST /admin/jobs/run-once
```

## Webhook Verification

`GET /webhooks/whatsapp` must support Meta webhook verification.

Expected query params:

```txt
hub.mode
hub.verify_token
hub.challenge
```

If token matches `WHATSAPP_VERIFY_TOKEN`, return challenge with HTTP 200.

If token does not match, return HTTP 403.

## Simplified Inbound Payload

For local demo, support this simplified JSON:

```json
{
  "from": "+593991234567",
  "text": "Hola, quiero una evaluación gratuita para negociar una deuda"
}
```

Expected behavior:

1. normalize phone
2. find or create lead by phone contact
3. find or create conversation
4. save inbound message
5. classify intent
6. update lead status and intention
7. create outbound job
8. execute dry-run WhatsApp action
9. create review task when needed
10. write audit events

## Canonical CSV Import

The canonical CSV is the normalized import format accepted by the core import service. It is not necessarily the raw format received from each business source.

Raw source files should be transformed into canonical import rows before entering the core service. Source-specific fields must not become core product concepts unless the product model explicitly needs them.

Sample input:

```csv
Nombre,Telefono,Email,Fuente,Campaña
Maria,+593991234567,maria@example.com,meta,junio-consulta
```

Accepted column aliases should include:

```txt
Nombre, Name
Telefono, Teléfono, Phone
Email, Correo
Fuente, Source
Campaña, Campaign
```

Optional identity columns may be accepted by parsers and kept in audit payloads without adding database columns yet:

```txt
Cedula, Cédula
ExternalID, ExternalIDValue
```

These map to canonical `LeadImportRow` fields:

```txt
ExternalIDType
ExternalIDValue
RawSource
```

Raw Ximena XLSX source:

```txt
Hoja1: Nombre, Cedula, TELEFONOS, CALIFICACION
Hoja2: Nombre, Cedula, CORREO
join key: Cedula
```

This raw XLSX source should later be parsed by a source-specific adapter into canonical `LeadImportRow` values. XLSX parsing is not required for the current MVP slice, and raw fields such as `Cedula`, `CALIFICACION`, `TELEFONOS`, or `CORREO` should not leak as core lead/contact model concepts.

Import behavior:

* create import batch
* normalize phone
* normalize email
* create or update lead
* create contacts
* skip invalid rows with reason
* return import summary
* write audit events

## Dry-Run Outreach Endpoint

Endpoint:

```txt
POST /admin/campaigns/outreach/dry-run
```

Example request:

```json
{
  "campaign": "junio-consulta",
  "source": "meta",
  "template_name": "evaluacion_gratuita_intro",
  "limit": 50
}
```

Expected behavior:

* select eligible leads
* skip leads without valid phone
* skip opt-out leads
* create outbound template jobs in dry-run mode
* write audit events
* return summary

Example response:

```json
{
  "dry_run": true,
  "matched_leads": 50,
  "jobs_created": 48,
  "skipped": [
    {
      "lead_id": 12,
      "reason": "missing_valid_phone"
    },
    {
      "lead_id": 19,
      "reason": "opted_out"
    }
  ]
}
```

## Opt-Out Behavior

If intent is `no_interesado`:

* set lead status to `not_interested`
* set consent status to `opt_out`
* set `opt_out_at`
* close or mark conversation accordingly
* do not create future outreach jobs
* send at most one confirmation message:

```txt
Entendido. No volveremos a contactarte por este medio. Gracias.
```

## Review Task Rules

Create review tasks for:

* user asks for advisor/person/lawyer
* user asks to schedule a call or appointment
* message is unclear
* message is aggressive
* message is legally specific
* deterministic classifier returns `otro`
* LLM fails if enabled
* outbound action fails
* user requests certainty, guarantee, discount, or legal conclusion

## Audit Requirements

Write audit events for:

* import batch created
* lead created
* lead updated
* contact added
* inbound message received
* intent classified
* outbound job created
* outbound job dry-run executed
* review task created
* review task resolved
* opt-out recorded
* webhook verification failed

## Testing Requirements

Run:

```bash
go test ./...
```

Required tests:

* config default loading
* health endpoint
* admin auth middleware
* phone normalization
* email normalization
* canonical CSV import parsing
* duplicate lead/contact handling
* intent classifier
* opt-out behavior
* dry-run WhatsApp text
* dry-run WhatsApp template
* WhatsApp webhook verification
* simplified inbound payload
* review task creation
* dry-run outreach endpoint

No tests should require external services.

## Demo Acceptance Flow

The MVP is acceptable when the following works locally:

1. start app with `DRY_RUN=true`
2. run migrations
3. call `GET /health`
4. import sample CSV
5. run dry-run template outreach
6. simulate inbound WhatsApp message
7. inspect lead
8. inspect conversation
9. inspect review task
10. inspect audit events or logs
11. run `go test ./...`

## Definition of Done

The MVP is done when:

* local server starts
* SQLite database is created
* migrations apply cleanly
* CSV import works
* dry-run template outreach works
* WhatsApp webhook verification works
* simplified inbound message works
* deterministic intent classification works
* outbound jobs are recorded
* dry-run sends do not call external APIs
* review tasks are created
* admin endpoints require API key
* tests pass
* README contains demo curl commands
