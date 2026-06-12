package intake

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/akumagamer123/coaktiva-leads/internal/domain"
	"github.com/akumagamer123/coaktiva-leads/internal/store"
)

type LeadImporter struct {
	store *store.Store
}

type ImportParams struct {
	Filename string
	Reader   io.Reader
}

type ImportRowsParams struct {
	Filename string
	Rows     []LeadImportRow
}

// LeadImportRow is the canonical import input for the core intake service.
// Source-specific adapters, such as a future Ximena XLSX parser, should emit
// this shape instead of leaking raw workbook columns into the core importer.
type LeadImportRow struct {
	Name     string
	Phone    string
	Email    string
	Source   string
	Campaign string

	ExternalIDType  string
	ExternalIDValue string
	RawSource       string
}

type ImportSummary struct {
	BatchID             int64
	RowsTotal           int
	RowsImported        int
	RowsRejected        int
	CreatedLeads        int
	UpdatedLeads        int
	ContactsAddedOrSeen int
	RejectedRows        []RejectedRow
}

type RejectedRow struct {
	RowNumber int
	Reason    string
}

func NewLeadImporter(store *store.Store) *LeadImporter {
	return &LeadImporter{store: store}
}

func (i *LeadImporter) ImportCSV(ctx context.Context, params ImportParams) (ImportSummary, error) {
	rows, err := ParseCanonicalCSV(params.Reader)
	if err != nil {
		return ImportSummary{}, err
	}

	return i.ImportLeadRows(ctx, ImportRowsParams{
		Filename: params.Filename,
		Rows:     rows,
	})
}

func ParseCanonicalCSV(reader io.Reader) ([]LeadImportRow, error) {
	// TODO: ParseXimenaWorkbook should later parse Hoja1 and Hoja2, join by
	// Cedula, and emit canonical LeadImportRow records. Do not add XLSX parsing
	// to this canonical CSV parser.
	if reader == nil {
		return nil, errors.New("csv reader is required")
	}

	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1

	headers, err := csvReader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("csv is empty")
		}
		return nil, fmt.Errorf("read csv header: %w", err)
	}

	columns := mapColumns(headers)
	if _, ok := columns["phone"]; !ok {
		if _, ok := columns["email"]; !ok {
			return nil, errors.New("csv must include at least one phone or email column")
		}
	}

	rows := make([]LeadImportRow, 0)
	for {
		record, err := csvReader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv row: %w", err)
		}

		row := LeadImportRow{
			Name:     getColumn(record, columns, "name"),
			Phone:    getColumn(record, columns, "phone"),
			Email:    getColumn(record, columns, "email"),
			Source:   getColumn(record, columns, "source"),
			Campaign: getColumn(record, columns, "campaign"),
		}
		if cedula := getColumn(record, columns, "cedula"); cedula != "" {
			row.ExternalIDType = "cedula"
			row.ExternalIDValue = cedula
		} else if externalID := getColumn(record, columns, "external_id"); externalID != "" {
			row.ExternalIDType = "external_id"
			row.ExternalIDValue = externalID
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (i *LeadImporter) ImportLeadRows(ctx context.Context, params ImportRowsParams) (ImportSummary, error) {
	summary := ImportSummary{}
	batchID, err := i.store.CreateImportBatch(ctx, store.CreateImportBatchParams{
		Filename: params.Filename,
	})
	if err != nil {
		return ImportSummary{}, err
	}
	summary.BatchID = batchID

	if err := i.audit(ctx, "import_batch", batchID, "import_batch_created", map[string]any{
		"filename": params.Filename,
	}); err != nil {
		return ImportSummary{}, err
	}

	for index, row := range params.Rows {
		rowNumber := index + 2
		summary.RowsTotal++

		if err := i.importRow(ctx, batchID, rowNumber, row, &summary); err != nil {
			return ImportSummary{}, err
		}
	}

	summary.RowsRejected = len(summary.RejectedRows)
	if err := i.store.FinishImportBatch(ctx, store.FinishImportBatchParams{
		ID:           batchID,
		RowsTotal:    summary.RowsTotal,
		RowsImported: summary.RowsImported,
		RowsRejected: summary.RowsRejected,
	}); err != nil {
		return ImportSummary{}, err
	}

	if err := i.audit(ctx, "import_batch", batchID, "import_batch_finished", map[string]any{
		"rows_total":    summary.RowsTotal,
		"rows_imported": summary.RowsImported,
		"rows_rejected": summary.RowsRejected,
	}); err != nil {
		return ImportSummary{}, err
	}

	return summary, nil
}

func (i *LeadImporter) importRow(ctx context.Context, batchID int64, rowNumber int, row LeadImportRow, summary *ImportSummary) error {
	normalizedPhone, phoneValid := domain.NormalizePhone(row.Phone)
	normalizedEmail, emailValid := domain.NormalizeEmail(row.Email)
	if !phoneValid && !emailValid {
		summary.reject(rowNumber, "missing_valid_contact")
		return nil
	}

	lead, found, err := i.findLead(ctx, phoneValid, normalizedPhone, emailValid, normalizedEmail)
	if err != nil {
		return err
	}

	if found {
		var changed bool
		lead, changed, err = i.store.UpdateLeadBasic(ctx, store.UpdateLeadBasicParams{
			ID:       lead.ID,
			Name:     row.Name,
			Source:   row.Source,
			Campaign: row.Campaign,
		})
		if err != nil {
			return err
		}
		summary.UpdatedLeads++
		if err := i.audit(ctx, "lead", lead.ID, "lead_updated", map[string]any{
			"batch_id":          batchID,
			"row_number":        rowNumber,
			"changed":           changed,
			"external_id_type":  row.ExternalIDType,
			"external_id_value": row.ExternalIDValue,
			"raw_source":        row.RawSource,
		}); err != nil {
			return err
		}
	} else {
		lead, err = i.store.CreateLead(ctx, store.CreateLeadParams{
			Name:     row.Name,
			Source:   row.Source,
			Campaign: row.Campaign,
		})
		if err != nil {
			return err
		}
		summary.CreatedLeads++
		if err := i.audit(ctx, "lead", lead.ID, "lead_created", map[string]any{
			"batch_id":          batchID,
			"row_number":        rowNumber,
			"external_id_type":  row.ExternalIDType,
			"external_id_value": row.ExternalIDValue,
			"raw_source":        row.RawSource,
		}); err != nil {
			return err
		}
	}

	if phoneValid {
		contact, err := i.store.UpsertLeadContact(ctx, store.UpsertLeadContactParams{
			LeadID:          lead.ID,
			Type:            domain.ContactTypePhone,
			ValueRaw:        row.Phone,
			ValueNormalized: normalizedPhone,
			IsPrimary:       true,
			Valid:           true,
		})
		if err != nil {
			return err
		}
		summary.ContactsAddedOrSeen++
		if err := i.audit(ctx, "lead_contact", contact.ID, "contact_seen", map[string]any{
			"batch_id":   batchID,
			"lead_id":    contact.LeadID,
			"row_number": rowNumber,
			"type":       string(contact.Type),
			"raw_source": row.RawSource,
		}); err != nil {
			return err
		}
	}

	if emailValid {
		contact, err := i.store.UpsertLeadContact(ctx, store.UpsertLeadContactParams{
			LeadID:          lead.ID,
			Type:            domain.ContactTypeEmail,
			ValueRaw:        row.Email,
			ValueNormalized: normalizedEmail,
			Valid:           true,
		})
		if err != nil {
			return err
		}
		summary.ContactsAddedOrSeen++
		if err := i.audit(ctx, "lead_contact", contact.ID, "contact_seen", map[string]any{
			"batch_id":   batchID,
			"lead_id":    contact.LeadID,
			"row_number": rowNumber,
			"type":       string(contact.Type),
			"raw_source": row.RawSource,
		}); err != nil {
			return err
		}
	}

	summary.RowsImported++
	return nil
}

func (i *LeadImporter) findLead(ctx context.Context, phoneValid bool, normalizedPhone string, emailValid bool, normalizedEmail string) (domain.Lead, bool, error) {
	if phoneValid {
		lead, err := i.store.FindLeadByContact(ctx, domain.ContactTypePhone, normalizedPhone)
		if err == nil {
			return lead, true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return domain.Lead{}, false, err
		}
	}

	if emailValid {
		lead, err := i.store.FindLeadByContact(ctx, domain.ContactTypeEmail, normalizedEmail)
		if err == nil {
			return lead, true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return domain.Lead{}, false, err
		}
	}

	return domain.Lead{}, false, nil
}

func (i *LeadImporter) audit(ctx context.Context, entityType string, entityID int64, eventType string, payload map[string]any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal audit payload: %w", err)
	}

	return i.store.CreateAuditEvent(ctx, store.CreateAuditEventParams{
		EntityType:  entityType,
		EntityID:    entityID,
		EventType:   eventType,
		ActorType:   "system",
		PayloadJSON: string(payloadJSON),
	})
}

func (s *ImportSummary) reject(rowNumber int, reason string) {
	s.RejectedRows = append(s.RejectedRows, RejectedRow{
		RowNumber: rowNumber,
		Reason:    reason,
	})
}

func mapColumns(headers []string) map[string]int {
	columns := make(map[string]int, len(headers))
	for index, header := range headers {
		if canonical, ok := canonicalColumn(header); ok {
			columns[canonical] = index
		}
	}

	return columns
}

func canonicalColumn(header string) (string, bool) {
	key := normalizeHeader(header)
	switch key {
	case "nombre", "name":
		return "name", true
	case "telefono", "phone":
		return "phone", true
	case "email", "correo":
		return "email", true
	case "fuente", "source":
		return "source", true
	case "campana", "campaign":
		return "campaign", true
	case "cedula":
		return "cedula", true
	case "externalid", "externalidvalue":
		return "external_id", true
	default:
		return "", false
	}
}

func normalizeHeader(header string) string {
	key := strings.ToLower(strings.TrimSpace(header))
	replacer := strings.NewReplacer(
		"á", "a",
		"é", "e",
		"í", "i",
		"ó", "o",
		"ú", "u",
		"ñ", "n",
	)
	return replacer.Replace(key)
}

func getColumn(record []string, columns map[string]int, name string) string {
	index, ok := columns[name]
	if !ok || index >= len(record) {
		return ""
	}

	return strings.TrimSpace(record[index])
}
