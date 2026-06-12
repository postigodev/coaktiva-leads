package domain

type LeadStatus string

const (
	LeadStatusNew                  LeadStatus = "new"
	LeadStatusContacted            LeadStatus = "contacted"
	LeadStatusQualified            LeadStatus = "qualified"
	LeadStatusAppointmentRequested LeadStatus = "appointment_requested"
	LeadStatusWaitingHuman         LeadStatus = "waiting_human"
	LeadStatusClosed               LeadStatus = "closed"
	LeadStatusNotInterested        LeadStatus = "not_interested"
	LeadStatusError                LeadStatus = "error"
)

type ConsentStatus string

const (
	ConsentStatusUnknown  ConsentStatus = "unknown"
	ConsentStatusOptIn    ConsentStatus = "opt_in"
	ConsentStatusOptOut   ConsentStatus = "opt_out"
	ConsentStatusDisputed ConsentStatus = "disputed"
)

type ContactType string

const (
	ContactTypePhone ContactType = "phone"
	ContactTypeEmail ContactType = "email"
)

type Lead struct {
	ID              int64
	Name            string
	Source          string
	Campaign        string
	Intention       string
	Status          LeadStatus
	AssignedTo      string
	ConsentStatus   ConsentStatus
	OptInSource     string
	OptInAt         string
	OptOutAt        string
	LastContactedAt string
	CreatedAt       string
	UpdatedAt       string
}

type LeadContact struct {
	ID              int64
	LeadID          int64
	Type            ContactType
	ValueRaw        string
	ValueNormalized string
	IsPrimary       bool
	Valid           bool
	CreatedAt       string
	UpdatedAt       string
}
