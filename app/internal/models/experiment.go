package models

import "time"

const (
	ExperimentDraft   = "draft"
	ExperimentRunning = "running"
	ExperimentEnded   = "ended"

	VariantA = "a"
	VariantB = "b"
)

// Experiment is an A/B test of a form: A is the published version, B a changed copy.
// Both are versions of the same form and share its link.
type Experiment struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	// DraftFormID is the hidden form where version B is edited; nil once it started.
	DraftFormID *string `json:"draft_form_id"`
	AVersion    *int    `json:"a_version"`
	BVersion    *int    `json:"b_version"`
	// Split is the share of visitors who get version B, in percent (10 to 90).
	Split     int               `json:"split"`
	Winner    *string           `json:"winner"`
	CreatedAt time.Time         `json:"created_at"`
	StartedAt *time.Time        `json:"started_at"`
	EndedAt   *time.Time        `json:"ended_at"`
	Results   ExperimentResults `json:"results"`
	// MissingFields (draft only) are labels of questions that an enabled integration
	// uses and version B no longer has.
	MissingFields []string `json:"missing_fields"`
}

type ExperimentResults struct {
	A VariantStats `json:"a"`
	B VariantStats `json:"b"`
}

// VariantStats counts what happened to the visitors of one version during the test.
type VariantStats struct {
	Views   int `json:"views"`
	Starts  int `json:"starts"`
	Submits int `json:"submits"`
	// Hot is how many responses scored as hot leads.
	Hot int `json:"hot"`
	// Meetings is how many responses booked a meeting.
	Meetings int `json:"meetings"`
}

// PublicExperiment tells a respondent's browser which version it got, so a new visit
// gets the same one.
type PublicExperiment struct {
	ID      string `json:"id"`
	Variant string `json:"variant"`
}
