# MODELS.md

# Coaktiva Leads Models

This document defines the initial domain models, statuses, enums, and SQLite schema for the MVP.

The schema should support commercial lead intake, WhatsApp conversations, dry-run outreach, review tasks, and audit logs.

## Model Principles

A lead is not the same as a phone number.

A lead may have multiple contact methods.

Contact methods should be normalized and deduplicated.

External integrations must be optional.

Outbound side effects must be represented as jobs.

Important state changes must be audited.

## Lead

Represents a potential customer.

### Fields

```txt
id
name
source
campaign
intention
status
assigned_to
consent_status
opt_in_source
opt_in_at
opt_out_at
last_contacted_at
created_at
updated_at
```

### Statuses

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

### Consent Statuses

```txt
unknown
opt_in
opt_out
disputed
```

## Lead Contact

Represents a contact method attached to a lead.

### Fields

```txt
id
lead_id
type
value_raw
value_normalized
is_primary
valid
created_at
updated_at
```

### Types

```txt
phone
email
```

### Rules

* `value_raw` stores the imported value.
* `value_normalized` stores the canonical value.
* phone values should normalize toward E.164 when possible.
* email values should be lowercased and trimmed.
* a lead may have multiple contacts.
* contacts should be unique by `(type, value_normalized)`.

## Import Batch

Represents a CSV import attempt.

### Fields

```txt
id
filename
source
campaign
rows_total
rows_imported
rows_rejected
dry_run
created_at
```

## Conversation

Represents a WhatsApp conversation.

### Fields

```txt
id
lead_id
channel
phone_e164
state
last_action
last_inbound_at
service_window_expires_at
created_at
updated_at
```

### States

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

### Channels

```txt
whatsapp
```

Future channels may include:

```txt
email
web
manual
```

## Message

Represents an inbound or outbound message.

### Fields

```txt
id
conversation_id
direction
channel
provider_message_id
phone_e164
message_type
body
media_id
raw_json
created_at
```

### Directions

```txt
inbound
outbound
```

### Message Types

```txt
text
template
image
document
audio
unknown
```

### Idempotency

When `provider_message_id` exists, use:

```txt
UNIQUE(channel, provider_message_id)
```

## Outbound Job

Represents a side effect to be sent or dry-run logged.

### Fields

```txt
id
lead_id
conversation_id
phone_e164
kind
idempotency_key
payload_json
status
attempts
last_error
provider_response_json
scheduled_at
sent_at
created_at
updated_at
```

### Kinds

```txt
whatsapp_text
whatsapp_template
email
```

### Statuses

```txt
queued
sent
skipped
failed
dry_run
```

### Rules

* every outbound WhatsApp send creates an outbound job
* dry-run sends must still create jobs
* jobs must have idempotency keys
* retries must not duplicate sends

## Review Task

Represents work that requires human attention.

### Fields

```txt
id
lead_id
conversation_id
kind
status
priority
payload_json
result_json
assigned_to
created_at
updated_at
```

### Kinds

```txt
human_handoff
appointment_request
unclear_case
legal_specific_question
aggressive_message
opt_out_review
outbound_failure
```

### Statuses

```txt
open
resolved
cancelled
```

### Priorities

```txt
low
normal
high
urgent
```

## Audit Event

Represents an append-only event for traceability.

### Fields

```txt
id
entity_type
entity_id
event_type
actor_type
payload_json
created_at
```

### Entity Types

```txt
lead
lead_contact
import_batch
conversation
message
outbound_job
review_task
webhook
system
```

### Actor Types

```txt
system
admin
webhook
agent
adapter
```

### Event Types

```txt
import_batch_created
lead_created
lead_updated
contact_added
contact_updated
inbound_message_received
intent_classified
conversation_created
conversation_updated
outbound_job_created
outbound_job_dry_run
outbound_job_sent
outbound_job_failed
review_task_created
review_task_resolved
lead_marked_not_interested
opt_out_recorded
webhook_verification_failed
```

## Intentions

Supported lead intentions:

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

## SQLite Schema

Initial schema:

```sql
CREATE TABLE IF NOT EXISTS leads (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT,
  source TEXT,
  campaign TEXT,
  intention TEXT,
  status TEXT NOT NULL DEFAULT 'new',
  assigned_to TEXT,
  consent_status TEXT NOT NULL DEFAULT 'unknown',
  opt_in_source TEXT,
  opt_in_at TEXT,
  opt_out_at TEXT,
  last_contacted_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_leads_status ON leads(status);
CREATE INDEX IF NOT EXISTS idx_leads_source_campaign ON leads(source, campaign);
CREATE INDEX IF NOT EXISTS idx_leads_consent_status ON leads(consent_status);

CREATE TABLE IF NOT EXISTS lead_contacts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  lead_id INTEGER NOT NULL,
  type TEXT NOT NULL,
  value_raw TEXT NOT NULL,
  value_normalized TEXT NOT NULL,
  is_primary INTEGER NOT NULL DEFAULT 0,
  valid INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(type, value_normalized),
  FOREIGN KEY (lead_id) REFERENCES leads(id)
);

CREATE INDEX IF NOT EXISTS idx_lead_contacts_lead_id ON lead_contacts(lead_id);
CREATE INDEX IF NOT EXISTS idx_lead_contacts_type_value ON lead_contacts(type, value_normalized);

CREATE TABLE IF NOT EXISTS import_batches (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  filename TEXT,
  source TEXT,
  campaign TEXT,
  rows_total INTEGER NOT NULL DEFAULT 0,
  rows_imported INTEGER NOT NULL DEFAULT 0,
  rows_rejected INTEGER NOT NULL DEFAULT 0,
  dry_run INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS conversations (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  lead_id INTEGER,
  channel TEXT NOT NULL DEFAULT 'whatsapp',
  phone_e164 TEXT NOT NULL,
  state TEXT NOT NULL,
  last_action TEXT,
  last_inbound_at TEXT,
  service_window_expires_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  FOREIGN KEY (lead_id) REFERENCES leads(id)
);

CREATE INDEX IF NOT EXISTS idx_conversations_lead_id ON conversations(lead_id);
CREATE INDEX IF NOT EXISTS idx_conversations_phone_e164 ON conversations(phone_e164);
CREATE INDEX IF NOT EXISTS idx_conversations_state ON conversations(state);

CREATE TABLE IF NOT EXISTS messages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  conversation_id INTEGER,
  direction TEXT NOT NULL,
  channel TEXT NOT NULL,
  provider_message_id TEXT,
  phone_e164 TEXT NOT NULL,
  message_type TEXT NOT NULL,
  body TEXT,
  media_id TEXT,
  raw_json TEXT,
  created_at TEXT NOT NULL,
  UNIQUE(channel, provider_message_id),
  FOREIGN KEY (conversation_id) REFERENCES conversations(id)
);

CREATE INDEX IF NOT EXISTS idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX IF NOT EXISTS idx_messages_phone_e164 ON messages(phone_e164);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);

CREATE TABLE IF NOT EXISTS outbound_jobs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  lead_id INTEGER,
  conversation_id INTEGER,
  phone_e164 TEXT NOT NULL,
  kind TEXT NOT NULL,
  idempotency_key TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'queued',
  attempts INTEGER NOT NULL DEFAULT 0,
  last_error TEXT,
  provider_response_json TEXT,
  scheduled_at TEXT,
  sent_at TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(idempotency_key),
  FOREIGN KEY (lead_id) REFERENCES leads(id),
  FOREIGN KEY (conversation_id) REFERENCES conversations(id)
);

CREATE INDEX IF NOT EXISTS idx_outbound_jobs_status ON outbound_jobs(status);
CREATE INDEX IF NOT EXISTS idx_outbound_jobs_lead_id ON outbound_jobs(lead_id);
CREATE INDEX IF NOT EXISTS idx_outbound_jobs_scheduled_at ON outbound_jobs(scheduled_at);

CREATE TABLE IF NOT EXISTS review_tasks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  lead_id INTEGER,
  conversation_id INTEGER,
  kind TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'open',
  priority TEXT NOT NULL DEFAULT 'normal',
  payload_json TEXT NOT NULL,
  result_json TEXT,
  assigned_to TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  FOREIGN KEY (lead_id) REFERENCES leads(id),
  FOREIGN KEY (conversation_id) REFERENCES conversations(id)
);

CREATE INDEX IF NOT EXISTS idx_review_tasks_status ON review_tasks(status);
CREATE INDEX IF NOT EXISTS idx_review_tasks_lead_id ON review_tasks(lead_id);
CREATE INDEX IF NOT EXISTS idx_review_tasks_kind ON review_tasks(kind);

CREATE TABLE IF NOT EXISTS audit_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  entity_type TEXT NOT NULL,
  entity_id INTEGER,
  event_type TEXT NOT NULL,
  actor_type TEXT NOT NULL DEFAULT 'system',
  payload_json TEXT,
  created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_events_entity ON audit_events(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_event_type ON audit_events(event_type);
CREATE INDEX IF NOT EXISTS idx_audit_events_created_at ON audit_events(created_at);
```

## Notes

SQLite does not strictly enforce enum values unless CHECK constraints are added.

For the MVP, validation may live in Go code first.

CHECK constraints can be added later once the states stabilize.
