package models

import (
	"encoding/json"
	"time"
)

// Response is one submission to a published form. Answers holds only the
// cleaned answers of fields that were visible at submission time.
type Response struct {
	ID          string         `json:"id"`
	FormID      string         `json:"form_id"`
	VersionID   string         `json:"-"`
	Version     int            `json:"version"`
	Answers     map[string]any `json:"answers"`
	SubmittedAt time.Time      `json:"submitted_at"`
	// Meta is the traffic source captured by the public form (utm_*, click ids, referrer).
	Meta map[string]string `json:"meta,omitempty"`
	// Tracking is matching data for the Meta Conversions API (see SanitizeTracking).
	// Never sent to the dashboard nor to webhooks.
	Tracking     map[string]string `json:"-"`
	ExperimentID *string           `json:"-"`
	Variant      *string           `json:"-"`
	// Score is nil when the form had no scoring.
	Score *Score `json:"score,omitempty"`
	// Booking is the meeting picked on the ending screen, if any (read only).
	Booking *ResponseBooking `json:"booking,omitempty"`
	// Deliveries is the status of each integration for this response (read only).
	Deliveries json.RawMessage `json:"deliveries,omitempty"`
}
