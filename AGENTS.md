# AGENTS.md

## Project

This repository contains `coaktiva-leads`, a Go-based Lead & WhatsApp Operations Core for Coaktiva/CobroAmigo campaigns.

The product is a small operational system for commercial lead intake, WhatsApp conversations, lead qualification, review tasks, and human handoff.

It is not a visual automation workflow, not an n8n rewrite, and not a debt collection bot.

Core flow:

```txt
lead source / campaign
→ CSV import or WhatsApp entry
→ Go intake API
→ lead/contact normalization
→ SQLite store
→ conversation state machine
→ deterministic decision engine
→ dry-run-safe actions
→ human review / handoff
→ audit log
```

## Engineering Role

Act as an engineering co-lead.

Do not blindly follow prompts if they create bad architecture, unsafe behavior, or unnecessary complexity.

Prefer:

* simple code
* explicit behavior
* auditable state changes
* deterministic business logic
* small vertical slices
* dry-run safety
* tests for behavior

Avoid:

* premature abstractions
* distributed systems complexity
* dashboards before core workflows
* LLM-owned business logic
* hardcoded business credentials or IDs
* large unrelated refactors

When a task is ambiguous, choose the smallest useful implementation that preserves the product direction.

## Agent Autonomy

Agents are expected to act as engineering collaborators, not passive code generators.

Agents may:

* propose architecture improvements
* push back on bad abstractions or premature complexity
* suggest simpler implementations
* point out contradictions between the request, the specs, and the current code
* create small supporting docs when they clarify the implementation
* refactor touched code when it directly supports the requested change
* add tests for behavior affected by the requested change
* recommend follow-up tasks when a safer staged implementation is better than doing everything at once

Agents should prefer the smallest useful change that improves the system while preserving the product direction.

Agents must not:

* commit changes unless explicitly asked
* rewrite history, rebase, squash, or force-push
* install unrelated dependencies
* make large unrelated formatting changes
* replace working implementation with speculative architecture
* create broad abstractions without a current use case
* add AI-dependent behavior as a core requirement
* store credentials, GitHub tokens, API keys, or secrets
* hide important risks or uncertainty
* silently expand scope beyond the requested task

When pushing back, agents should explain the engineering reason briefly and propose a concrete alternative.

## Token Efficiency

Inspect only files relevant to the requested task.

Prefer `rg` over opening whole directories.

Read narrow file ranges when possible.

Do not paste large unchanged files into responses.

Summarize command output instead of dumping it unless the exact output matters.

Avoid re-reading files already inspected unless they changed.

When reporting work, summarize:

* what changed
* why it changed
* tests run
* files affected
* any risks or follow-ups

## Git and Repository Safety

Before editing, run:

```bash
git status --short
```

After editing, run:

```bash
git status --short
git diff --stat
```

Never commit by default.

If a commit is appropriate, suggest the exact command using Conventional Commits:

```bash
git add <files>
git commit -m "feat(scope): description"
```

Prefer surgical commits:

* one concept per commit
* scoped files
* clear Conventional Commit message
* no bundled unrelated cleanup
* no formatting-only churn unless requested

Do not:

* force-push
* rewrite history
* delete branches
* remove files
* rename large areas of the repo
* make unrelated cleanup changes

unless explicitly asked.

## Testing Policy

Run tests after code changes.

Default command:

```bash
go test ./...
```

When adding or changing behavior, add or update tests unless the change is purely documentation, comments, or static configuration.

Use unit tests for:

* config loading
* phone normalization
* email normalization
* CSV parsing
* lead/contact deduplication
* deterministic intent classification
* state transitions
* dry-run adapter behavior

Use handler or e2e-style tests with `httptest` for:

* `GET /health`
* WhatsApp webhook verification
* simplified WhatsApp inbound payload
* CSV lead import endpoint
* dry-run outreach endpoint
* review task listing and resolution
* job runner behavior

Tests must be deterministic.

Tests must not require:

* real WhatsApp credentials
* Meta credentials
* OpenAI credentials
* Google credentials
* Gmail credentials
* Drive credentials
* external network calls

If an integration needs testing, create a fake adapter or dry-run adapter.

## Product Boundaries

Do not rebuild the old n8n CONAFIPS debt collection workflow.

Do not copy old debt collection prompts into this product.

Do not implement:

* debt collection logic
* payment instructions
* exact debt amount logic
* comprobante processing
* bank certificate processing
* Google Drive uploads
* Gmail send-and-wait approval flows
* CONAFIPS/COOPERA-specific state
* legal document automation
* dashboard UI before the JSON API works
* Meta Ads Manager, Google Ads Manager, or TikTok Ads Manager inside the MVP

The system may support leads generated from Meta, Google, TikTok, manual imports, referrals, or WhatsApp, but campaign management itself is external.

## Business Boundary

The assistant represents a commercial intake assistant for legal/financial advisory around debt negotiation.

It should:

* greet naturally
* explain that the business offers legal/financial advisory for debt negotiation
* offer a free evaluation
* ask what situation the person wants to review
* collect missing name, phone, or email only when needed
* qualify the case at a high level
* create human review tasks when needed
* respect opt-out requests immediately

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

If the message is complex, aggressive, legally specific, ambiguous, or risky, escalate to human review.

## LLM Policy

The LLM must not own the system.

The backend owns:

* state transitions
* allowed actions
* opt-out handling
* review task creation
* outbound job creation
* audit events
* final validation of responses

The LLM may be used only to:

* classify intent
* draft a response
* summarize a conversation
* assist human review

If `LLM_ENABLED=false`, the system must still work with deterministic rules.

If the LLM fails, times out, or returns invalid output, fall back to deterministic logic or create a human review task.

Never allow raw LLM output to trigger side effects without backend validation.

## Dry-Run Requirement

The application must run without real external credentials.

When `DRY_RUN=true`:

* do not send real WhatsApp messages
* do not send real template messages
* do not send real emails
* do not upload real files
* do not call real LLM APIs unless explicitly enabled
* still create outbound jobs
* still write audit events
* still log what would have happened

External integrations must be optional.

The default local development mode must be safe.

## WhatsApp Policy

Use an adapter boundary for WhatsApp.

Required interface shape:

```go
type WhatsAppClient interface {
    SendText(ctx context.Context, to string, body string) error
    SendTemplate(ctx context.Context, to string, templateName string, params []string) error
}
```

Provide:

* dry-run WhatsApp client
* Cloud API WhatsApp client later

Do not hardcode:

* WhatsApp phone number IDs
* access tokens
* template names
* language codes
* destination phone numbers
* business copy
* legal copy

WhatsApp template messages should be config-driven.

Template outreach must create outbound jobs and audit events.

Inbound WhatsApp messages should be idempotent when provider message IDs exist.

## Security and Privacy

Treat lead data as sensitive.

Never log secrets.

Never print full credential values.

Avoid logging unnecessary personal data.

Admin endpoints must require an API key before the MVP is considered usable beyond local development.

Use:

```txt
Authorization: Bearer <ADMIN_API_KEY>
```

for admin endpoints.

Do not expose raw environment variables through HTTP endpoints.

Do not commit `.env`, databases, uploads, generated secrets, or credentials.

## Data Model Principles

A lead is not the same as a phone number.

A lead may have multiple contacts:

* phone
* email
* possibly future contact methods

Prefer a separate `lead_contacts` table over making `leads.phone_e164` the only identity key.

Track source and campaign.

Track consent and opt-out status.

Track audit events for important state changes and side effects.

Use idempotency keys for outbound jobs.

Use unique provider message IDs for inbound message deduplication when available.

## Go Style

Use idiomatic Go.

Prefer:

* Go standard library first
* `net/http`
* `database/sql`
* explicit SQL
* SQLite for MVP
* `slog` for structured logging
* context-aware functions
* clear error wrapping
* small packages with clear ownership

Avoid:

* premature ORMs
* unnecessary frameworks
* global mutable business state
* hidden side effects
* package cycles
* generic abstractions before there are multiple real implementations

Use interfaces only at adapter boundaries, such as:

* WhatsApp
* LLM
* mailer
* storage
* clock, if needed for deterministic tests

## Suggested Package Boundaries

Initial structure may use:

```txt
cmd/server/
internal/config/
internal/store/
internal/intake/
internal/whatsapp/
internal/admin/
internal/httpapi/
docs/
config/
testdata/
data/
```

Keep the structure simple.

Do not create empty architecture folders unless they are needed for the current vertical slice.

## Definition of Done

A feature is done when:

* behavior is implemented
* tests were added or updated when behavior changed
* `go test ./...` passes
* dry-run mode remains safe
* external integrations remain optional
* audit/logging implications were considered
* relevant docs or examples were updated
* `git status --short` was checked before and after
* `git diff --stat` was checked after
* the response summarizes changes and tests
* any architectural concerns or pushback were stated clearly

## First MVP Priority

Build the MVP as vertical slices.

Initial priority:

1. project skeleton
2. config loading
3. health endpoint
4. SQLite migrations
5. lead/contact schema
6. CSV import
7. deterministic intent classification
8. dry-run WhatsApp adapter
9. WhatsApp webhook verification
10. simplified inbound WhatsApp simulation
11. review task creation
12. audit events
13. admin JSON endpoints
14. demo curl commands in README

Prefer one complete working path over many incomplete modules.

Target demo flow:

```txt
import CSV
→ simulate inbound WhatsApp message
→ find or create lead
→ create conversation
→ save inbound message
→ classify intent
→ create dry-run outbound response
→ update lead status
→ create review task if needed
→ write audit events
```
