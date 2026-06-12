package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/akumagamer123/coaktiva-leads/internal/domain"
)

type CreateLeadParams struct {
	Name          string
	Source        string
	Campaign      string
	Intention     string
	Status        domain.LeadStatus
	ConsentStatus domain.ConsentStatus
}

type UpsertLeadContactParams struct {
	LeadID          int64
	Type            domain.ContactType
	ValueRaw        string
	ValueNormalized string
	IsPrimary       bool
	Valid           bool
}

type UpdateLeadBasicParams struct {
	ID       int64
	Name     string
	Source   string
	Campaign string
}

func (s *Store) CreateLead(ctx context.Context, params CreateLeadParams) (domain.Lead, error) {
	status := params.Status
	if status == "" {
		status = domain.LeadStatusNew
	}

	consentStatus := params.ConsentStatus
	if consentStatus == "" {
		consentStatus = domain.ConsentStatusUnknown
	}

	result, err := s.db.ExecContext(ctx, `
INSERT INTO leads (
  name,
  source,
  campaign,
  intention,
  status,
  consent_status,
  created_at,
  updated_at
) VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		params.Name,
		params.Source,
		params.Campaign,
		params.Intention,
		status,
		consentStatus,
	)
	if err != nil {
		return domain.Lead{}, fmt.Errorf("create lead: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.Lead{}, fmt.Errorf("get created lead id: %w", err)
	}

	return s.GetLeadByID(ctx, id)
}

func (s *Store) GetLeadByID(ctx context.Context, id int64) (domain.Lead, error) {
	return scanLead(s.db.QueryRowContext(ctx, selectLeadSQL+` WHERE id = ?`, id))
}

func (s *Store) FindLeadByContact(ctx context.Context, contactType domain.ContactType, normalizedValue string) (domain.Lead, error) {
	return scanLead(s.db.QueryRowContext(ctx, selectLeadSQL+`
JOIN lead_contacts lc ON lc.lead_id = leads.id
WHERE lc.type = ? AND lc.value_normalized = ?`, contactType, normalizedValue))
}

func (s *Store) UpdateLeadBasic(ctx context.Context, params UpdateLeadBasicParams) (domain.Lead, bool, error) {
	current, err := s.GetLeadByID(ctx, params.ID)
	if err != nil {
		return domain.Lead{}, false, err
	}

	name := firstNonEmpty(params.Name, current.Name)
	source := firstNonEmpty(params.Source, current.Source)
	campaign := firstNonEmpty(params.Campaign, current.Campaign)
	changed := name != current.Name || source != current.Source || campaign != current.Campaign
	if !changed {
		return current, false, nil
	}

	_, err = s.db.ExecContext(ctx, `
UPDATE leads
SET name = ?,
    source = ?,
    campaign = ?,
    updated_at = datetime('now')
WHERE id = ?`,
		name,
		source,
		campaign,
		params.ID,
	)
	if err != nil {
		return domain.Lead{}, false, fmt.Errorf("update lead basic fields: %w", err)
	}

	updated, err := s.GetLeadByID(ctx, params.ID)
	if err != nil {
		return domain.Lead{}, false, err
	}

	return updated, true, nil
}

func (s *Store) UpsertLeadContact(ctx context.Context, params UpsertLeadContactParams) (domain.LeadContact, error) {
	if params.LeadID == 0 {
		return domain.LeadContact{}, errors.New("lead id is required")
	}
	if params.Type == "" {
		return domain.LeadContact{}, errors.New("contact type is required")
	}
	if params.ValueNormalized == "" {
		return domain.LeadContact{}, errors.New("normalized contact value is required")
	}

	_, err := s.db.ExecContext(ctx, `
INSERT INTO lead_contacts (
  lead_id,
  type,
  value_raw,
  value_normalized,
  is_primary,
  valid,
  created_at,
  updated_at
) VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))
ON CONFLICT(type, value_normalized) DO UPDATE SET
  value_raw = excluded.value_raw,
  is_primary = excluded.is_primary,
  valid = excluded.valid,
  updated_at = datetime('now')`,
		params.LeadID,
		params.Type,
		params.ValueRaw,
		params.ValueNormalized,
		boolToInt(params.IsPrimary),
		boolToInt(params.Valid),
	)
	if err != nil {
		return domain.LeadContact{}, fmt.Errorf("upsert lead contact: %w", err)
	}

	return s.getLeadContactByValue(ctx, params.Type, params.ValueNormalized)
}

func (s *Store) ListLeads(ctx context.Context, limit int) ([]domain.Lead, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := s.db.QueryContext(ctx, selectLeadSQL+` ORDER BY id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list leads: %w", err)
	}
	defer rows.Close()

	leads := make([]domain.Lead, 0)
	for rows.Next() {
		lead, err := scanLead(rows)
		if err != nil {
			return nil, err
		}
		leads = append(leads, lead)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list leads rows: %w", err)
	}

	return leads, nil
}

func (s *Store) getLeadContactByValue(ctx context.Context, contactType domain.ContactType, normalizedValue string) (domain.LeadContact, error) {
	return scanLeadContact(s.db.QueryRowContext(ctx, selectLeadContactSQL+` WHERE type = ? AND value_normalized = ?`, contactType, normalizedValue))
}

const selectLeadSQL = `
SELECT
  leads.id,
  leads.name,
  leads.source,
  leads.campaign,
  leads.intention,
  leads.status,
  leads.assigned_to,
  leads.consent_status,
  leads.opt_in_source,
  leads.opt_in_at,
  leads.opt_out_at,
  leads.last_contacted_at,
  leads.created_at,
  leads.updated_at
FROM leads`

const selectLeadContactSQL = `
SELECT
  id,
  lead_id,
  type,
  value_raw,
  value_normalized,
  is_primary,
  valid,
  created_at,
  updated_at
FROM lead_contacts`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanLead(row rowScanner) (domain.Lead, error) {
	var lead domain.Lead
	var name, source, campaign, intention, assignedTo, optInSource sql.NullString
	var optInAt, optOutAt, lastContactedAt sql.NullString

	err := row.Scan(
		&lead.ID,
		&name,
		&source,
		&campaign,
		&intention,
		&lead.Status,
		&assignedTo,
		&lead.ConsentStatus,
		&optInSource,
		&optInAt,
		&optOutAt,
		&lastContactedAt,
		&lead.CreatedAt,
		&lead.UpdatedAt,
	)
	if err != nil {
		return domain.Lead{}, err
	}

	lead.Name = nullString(name)
	lead.Source = nullString(source)
	lead.Campaign = nullString(campaign)
	lead.Intention = nullString(intention)
	lead.AssignedTo = nullString(assignedTo)
	lead.OptInSource = nullString(optInSource)
	lead.OptInAt = nullString(optInAt)
	lead.OptOutAt = nullString(optOutAt)
	lead.LastContactedAt = nullString(lastContactedAt)

	return lead, nil
}

func scanLeadContact(row rowScanner) (domain.LeadContact, error) {
	var contact domain.LeadContact
	var isPrimary, valid int

	err := row.Scan(
		&contact.ID,
		&contact.LeadID,
		&contact.Type,
		&contact.ValueRaw,
		&contact.ValueNormalized,
		&isPrimary,
		&valid,
		&contact.CreatedAt,
		&contact.UpdatedAt,
	)
	if err != nil {
		return domain.LeadContact{}, err
	}

	contact.IsPrimary = isPrimary == 1
	contact.Valid = valid == 1

	return contact, nil
}

func nullString(value sql.NullString) string {
	if !value.Valid {
		return ""
	}

	return value.String
}

func boolToInt(value bool) int {
	if value {
		return 1
	}

	return 0
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}

	return fallback
}
