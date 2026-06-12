package intake

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akumagamer123/coaktiva-leads/internal/config"
	"github.com/akumagamer123/coaktiva-leads/internal/domain"
	"github.com/akumagamer123/coaktiva-leads/internal/store"
)

func TestImportCSVCanonicalSpanishHeaders(t *testing.T) {
	ctx := context.Background()
	store := openImportTestStore(t)
	importer := NewLeadImporter(store)

	file, err := os.Open(filepath.Join("..", "..", "testdata", "leads.csv"))
	if err != nil {
		t.Fatalf("open test csv: %v", err)
	}
	defer file.Close()

	summary, err := importer.ImportCSV(ctx, ImportParams{
		Filename: "leads.csv",
		Reader:   file,
	})
	if err != nil {
		t.Fatalf("ImportCSV() error = %v", err)
	}

	if summary.RowsTotal != 4 {
		t.Fatalf("RowsTotal = %d, want 4", summary.RowsTotal)
	}
	if summary.RowsImported != 3 {
		t.Fatalf("RowsImported = %d, want 3", summary.RowsImported)
	}
	if summary.RowsRejected != 1 {
		t.Fatalf("RowsRejected = %d, want 1", summary.RowsRejected)
	}
	if summary.CreatedLeads != 2 {
		t.Fatalf("CreatedLeads = %d, want 2", summary.CreatedLeads)
	}
	if summary.UpdatedLeads != 1 {
		t.Fatalf("UpdatedLeads = %d, want 1", summary.UpdatedLeads)
	}
	if summary.ContactsAddedOrSeen != 5 {
		t.Fatalf("ContactsAddedOrSeen = %d, want 5", summary.ContactsAddedOrSeen)
	}
	if len(summary.RejectedRows) != 1 || summary.RejectedRows[0].Reason != "missing_valid_contact" {
		t.Fatalf("RejectedRows = %#v, want one missing_valid_contact", summary.RejectedRows)
	}

	leads, err := store.ListLeads(ctx, 10)
	if err != nil {
		t.Fatalf("ListLeads() error = %v", err)
	}
	if len(leads) != 2 {
		t.Fatalf("lead count = %d, want 2", len(leads))
	}

	phoneLead, err := store.FindLeadByContact(ctx, domain.ContactTypePhone, "+593991234567")
	if err != nil {
		t.Fatalf("FindLeadByContact(phone) error = %v", err)
	}
	if phoneLead.Name != "Maria Duplicada" {
		t.Fatalf("deduped lead name = %q, want Maria Duplicada", phoneLead.Name)
	}
	if phoneLead.Source != "meta" || phoneLead.Campaign != "junio-consulta" {
		t.Fatalf("source/campaign = %q/%q, want meta/junio-consulta", phoneLead.Source, phoneLead.Campaign)
	}

	emailLead, err := store.FindLeadByContact(ctx, domain.ContactTypeEmail, "carlos@example.com")
	if err != nil {
		t.Fatalf("FindLeadByContact(email) error = %v", err)
	}
	if emailLead.Name != "Carlos Email" {
		t.Fatalf("email-only lead name = %q, want Carlos Email", emailLead.Name)
	}

	assertImportBatchCounts(t, store, summary.BatchID, 4, 3, 1)
	assertAuditCount(t, store, "import_batch_created", 1)
	assertAuditCount(t, store, "import_batch_finished", 1)
	assertAuditCount(t, store, "lead_created", 2)
	assertAuditCount(t, store, "lead_updated", 1)
	assertAuditCount(t, store, "contact_seen", 5)
}

func TestParseCanonicalCSVRows(t *testing.T) {
	csvData := `Nombre,Telefono,Email,Fuente,Campaña,Cédula
Maria,0991234567,MARIA@EXAMPLE.COM,meta,junio-consulta,0102030405
`

	rows, err := ParseCanonicalCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("ParseCanonicalCSV() error = %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d, want 1", len(rows))
	}

	row := rows[0]
	if row.Name != "Maria" || row.Phone != "0991234567" || row.Email != "MARIA@EXAMPLE.COM" {
		t.Fatalf("row contact fields = %#v, want canonical CSV values", row)
	}
	if row.Source != "meta" || row.Campaign != "junio-consulta" {
		t.Fatalf("row source/campaign = %q/%q, want meta/junio-consulta", row.Source, row.Campaign)
	}
	if row.ExternalIDType != "cedula" || row.ExternalIDValue != "0102030405" {
		t.Fatalf("external ID = %q/%q, want cedula/0102030405", row.ExternalIDType, row.ExternalIDValue)
	}
}

func TestImportLeadRowsWithoutCSV(t *testing.T) {
	ctx := context.Background()
	store := openImportTestStore(t)
	importer := NewLeadImporter(store)

	summary, err := importer.ImportLeadRows(ctx, ImportRowsParams{
		Filename: "rows",
		Rows: []LeadImportRow{
			{
				Name:            "Direct Row",
				Phone:           "0993333333",
				Email:           "direct@example.com",
				Source:          "manual",
				Campaign:        "direct-import",
				ExternalIDType:  "external_id",
				ExternalIDValue: "raw-123",
				RawSource:       "unit-test",
			},
		},
	})
	if err != nil {
		t.Fatalf("ImportLeadRows() error = %v", err)
	}
	if summary.RowsImported != 1 || summary.CreatedLeads != 1 {
		t.Fatalf("summary imported/created = %d/%d, want 1/1", summary.RowsImported, summary.CreatedLeads)
	}

	lead, err := store.FindLeadByContact(ctx, domain.ContactTypePhone, "+593993333333")
	if err != nil {
		t.Fatalf("FindLeadByContact(phone) error = %v", err)
	}
	if lead.Name != "Direct Row" {
		t.Fatalf("lead name = %q, want Direct Row", lead.Name)
	}

	payload := auditPayload(t, store, "lead_created")
	if payload["external_id_type"] != "external_id" || payload["external_id_value"] != "raw-123" {
		t.Fatalf("audit external ID payload = %#v, want external_id/raw-123", payload)
	}
	if payload["raw_source"] != "unit-test" {
		t.Fatalf("audit raw_source = %#v, want unit-test", payload["raw_source"])
	}
}

func TestImportCSVAliasHeaders(t *testing.T) {
	ctx := context.Background()
	store := openImportTestStore(t)
	importer := NewLeadImporter(store)

	csvData := `Name,Phone,Correo,Source,Campaign
Ana Alias,593992222222,ANA@EXAMPLE.COM,google,alias-campaign
`

	summary, err := importer.ImportCSV(ctx, ImportParams{
		Filename: "aliases.csv",
		Reader:   strings.NewReader(csvData),
	})
	if err != nil {
		t.Fatalf("ImportCSV() error = %v", err)
	}

	if summary.RowsImported != 1 {
		t.Fatalf("RowsImported = %d, want 1", summary.RowsImported)
	}
	if summary.RowsRejected != 0 {
		t.Fatalf("RowsRejected = %d, want 0", summary.RowsRejected)
	}

	lead, err := store.FindLeadByContact(ctx, domain.ContactTypePhone, "+593992222222")
	if err != nil {
		t.Fatalf("FindLeadByContact(phone) error = %v", err)
	}
	if lead.Name != "Ana Alias" || lead.Source != "google" || lead.Campaign != "alias-campaign" {
		t.Fatalf("lead = %#v, want alias row values", lead)
	}

	emailLead, err := store.FindLeadByContact(ctx, domain.ContactTypeEmail, "ana@example.com")
	if err != nil {
		t.Fatalf("FindLeadByContact(email) error = %v", err)
	}
	if emailLead.ID != lead.ID {
		t.Fatalf("email lead ID = %d, want %d", emailLead.ID, lead.ID)
	}
}

func TestDocsDescribeXLSXAsFutureAdapter(t *testing.T) {
	for _, path := range []string{
		filepath.Join("..", "..", "docs", "MVP_SPEC.md"),
		filepath.Join("..", "..", "docs", "ARCHITECTURE.md"),
		filepath.Join("..", "..", "README.md"),
	} {
		t.Run(path, func(t *testing.T) {
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read doc: %v", err)
			}
			text := string(body)
			for _, want := range []string{
				"canonical",
				"Ximena",
				"future",
				"LeadImportRow",
			} {
				if !strings.Contains(text, want) {
					t.Fatalf("%s missing %q", path, want)
				}
			}
		})
	}
}

func openImportTestStore(t *testing.T) *store.Store {
	t.Helper()

	s, err := store.Open(context.Background(), config.Config{
		DBPath: filepath.Join(t.TempDir(), "app.db"),
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	})

	return s
}

func auditPayload(t *testing.T, s *store.Store, eventType string) map[string]any {
	t.Helper()

	var raw string
	if err := s.DB().QueryRow(`SELECT payload_json FROM audit_events WHERE event_type = ? ORDER BY id LIMIT 1`, eventType).Scan(&raw); err != nil {
		t.Fatalf("query audit payload %s: %v", eventType, err)
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatalf("unmarshal audit payload: %v", err)
	}

	return payload
}

func assertImportBatchCounts(t *testing.T, s *store.Store, batchID int64, rowsTotal int, rowsImported int, rowsRejected int) {
	t.Helper()

	var gotTotal, gotImported, gotRejected int
	err := s.DB().QueryRow(`
SELECT rows_total, rows_imported, rows_rejected
FROM import_batches
WHERE id = ?`, batchID).Scan(&gotTotal, &gotImported, &gotRejected)
	if err != nil {
		t.Fatalf("query import batch counts: %v", err)
	}
	if gotTotal != rowsTotal || gotImported != rowsImported || gotRejected != rowsRejected {
		t.Fatalf("batch counts = %d/%d/%d, want %d/%d/%d", gotTotal, gotImported, gotRejected, rowsTotal, rowsImported, rowsRejected)
	}
}

func assertAuditCount(t *testing.T, s *store.Store, eventType string, want int) {
	t.Helper()

	var got int
	if err := s.DB().QueryRow(`SELECT COUNT(*) FROM audit_events WHERE event_type = ?`, eventType).Scan(&got); err != nil {
		t.Fatalf("count audit event %s: %v", eventType, err)
	}
	if got != want {
		t.Fatalf("audit count for %s = %d, want %d", eventType, got, want)
	}
}
