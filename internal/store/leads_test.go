package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/akumagamer123/coaktiva-leads/internal/config"
	"github.com/akumagamer123/coaktiva-leads/internal/domain"
)

func TestCreateAndGetLead(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)

	lead, err := store.CreateLead(ctx, CreateLeadParams{
		Name:     "Maria",
		Source:   "meta",
		Campaign: "junio-consulta",
	})
	if err != nil {
		t.Fatalf("CreateLead() error = %v", err)
	}

	got, err := store.GetLeadByID(ctx, lead.ID)
	if err != nil {
		t.Fatalf("GetLeadByID() error = %v", err)
	}

	if got.ID == 0 {
		t.Fatal("lead ID = 0, want persisted ID")
	}
	if got.Name != "Maria" {
		t.Fatalf("Name = %q, want Maria", got.Name)
	}
	if got.Status != domain.LeadStatusNew {
		t.Fatalf("Status = %q, want %q", got.Status, domain.LeadStatusNew)
	}
	if got.ConsentStatus != domain.ConsentStatusUnknown {
		t.Fatalf("ConsentStatus = %q, want %q", got.ConsentStatus, domain.ConsentStatusUnknown)
	}
}

func TestUpsertLeadContactsAndFindLeadByContact(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)
	lead, err := store.CreateLead(ctx, CreateLeadParams{Name: "Maria"})
	if err != nil {
		t.Fatalf("CreateLead() error = %v", err)
	}

	phone, err := store.UpsertLeadContact(ctx, UpsertLeadContactParams{
		LeadID:          lead.ID,
		Type:            domain.ContactTypePhone,
		ValueRaw:        "0991234567",
		ValueNormalized: "+593991234567",
		IsPrimary:       true,
		Valid:           true,
	})
	if err != nil {
		t.Fatalf("UpsertLeadContact(phone) error = %v", err)
	}
	if phone.ID == 0 {
		t.Fatal("phone contact ID = 0, want persisted ID")
	}
	if phone.LeadID != lead.ID {
		t.Fatalf("phone LeadID = %d, want %d", phone.LeadID, lead.ID)
	}

	email, err := store.UpsertLeadContact(ctx, UpsertLeadContactParams{
		LeadID:          lead.ID,
		Type:            domain.ContactTypeEmail,
		ValueRaw:        "MARIA@EXAMPLE.COM",
		ValueNormalized: "maria@example.com",
		Valid:           true,
	})
	if err != nil {
		t.Fatalf("UpsertLeadContact(email) error = %v", err)
	}
	if email.LeadID != lead.ID {
		t.Fatalf("email LeadID = %d, want %d", email.LeadID, lead.ID)
	}

	found, err := store.FindLeadByContact(ctx, domain.ContactTypePhone, "+593991234567")
	if err != nil {
		t.Fatalf("FindLeadByContact(phone) error = %v", err)
	}
	if found.ID != lead.ID {
		t.Fatalf("found phone lead ID = %d, want %d", found.ID, lead.ID)
	}

	found, err = store.FindLeadByContact(ctx, domain.ContactTypeEmail, "maria@example.com")
	if err != nil {
		t.Fatalf("FindLeadByContact(email) error = %v", err)
	}
	if found.ID != lead.ID {
		t.Fatalf("found email lead ID = %d, want %d", found.ID, lead.ID)
	}
}

func TestDuplicateContactDoesNotCreateDuplicateOrMoveLead(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)

	first, err := store.CreateLead(ctx, CreateLeadParams{Name: "Maria"})
	if err != nil {
		t.Fatalf("CreateLead(first) error = %v", err)
	}
	second, err := store.CreateLead(ctx, CreateLeadParams{Name: "Ana"})
	if err != nil {
		t.Fatalf("CreateLead(second) error = %v", err)
	}

	contact, err := store.UpsertLeadContact(ctx, UpsertLeadContactParams{
		LeadID:          first.ID,
		Type:            domain.ContactTypePhone,
		ValueRaw:        "0991234567",
		ValueNormalized: "+593991234567",
		IsPrimary:       true,
		Valid:           true,
	})
	if err != nil {
		t.Fatalf("UpsertLeadContact(first) error = %v", err)
	}

	duplicate, err := store.UpsertLeadContact(ctx, UpsertLeadContactParams{
		LeadID:          second.ID,
		Type:            domain.ContactTypePhone,
		ValueRaw:        "+593991234567",
		ValueNormalized: "+593991234567",
		Valid:           true,
	})
	if err != nil {
		t.Fatalf("UpsertLeadContact(duplicate) error = %v", err)
	}
	if duplicate.ID != contact.ID {
		t.Fatalf("duplicate contact ID = %d, want %d", duplicate.ID, contact.ID)
	}
	if duplicate.LeadID != first.ID {
		t.Fatalf("duplicate LeadID = %d, want original lead %d", duplicate.LeadID, first.ID)
	}

	var count int
	if err := store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM lead_contacts WHERE type = ? AND value_normalized = ?`, domain.ContactTypePhone, "+593991234567").Scan(&count); err != nil {
		t.Fatalf("count duplicate contacts: %v", err)
	}
	if count != 1 {
		t.Fatalf("contact count = %d, want 1", count)
	}
}

func TestListLeadsWithLimit(t *testing.T) {
	ctx := context.Background()
	store := openTestStore(t)

	for _, name := range []string{"A", "B", "C"} {
		if _, err := store.CreateLead(ctx, CreateLeadParams{Name: name}); err != nil {
			t.Fatalf("CreateLead(%s) error = %v", name, err)
		}
	}

	leads, err := store.ListLeads(ctx, 2)
	if err != nil {
		t.Fatalf("ListLeads() error = %v", err)
	}
	if len(leads) != 2 {
		t.Fatalf("len(leads) = %d, want 2", len(leads))
	}
	if leads[0].Name != "A" || leads[1].Name != "B" {
		t.Fatalf("lead order = %q, %q; want A, B", leads[0].Name, leads[1].Name)
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()

	store, err := Open(context.Background(), config.Config{
		DBPath: filepath.Join(t.TempDir(), "app.db"),
	})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	})

	return store
}
