package models

import "time"

// EndingBooking shows the calendar on an ending screen so the lead picks a time.
type EndingBooking struct {
	// Show: "" always; "warm" for warm and hot leads; "hot" for hot leads only. The last
	// two need Settings.Scoring.
	Show  string `json:"show,omitempty"`
	Title string `json:"title,omitempty"` // "" means "Escolha o melhor horário"
}

// Allows tells whether a lead with this score sees the calendar. score is nil when the
// form has no scoring.
func (b *EndingBooking) Allows(score *Score) bool {
	if b == nil {
		return false
	}
	switch b.Show {
	case "":
		return true
	case "warm":
		return score != nil && (score.Level == ScoreWarm || score.Level == ScoreHot)
	case "hot":
		return score != nil && score.Level == ScoreHot
	}
	return false
}

// BookingConfig is how one form books meetings (table form_booking). Never public.
type BookingConfig struct {
	SellerIDs   []string `json:"seller_ids"`
	Minutes     int      `json:"minutes"`      // length of the meeting
	Days        int      `json:"days"`         // business days offered, counting today
	NoticeHours int      `json:"notice_hours"` // earliest start from now
	// Subject of the Pipedrive activity; accepts {field_id}.
	Subject string `json:"subject"`
	// StageID and LabelIDs are applied to the deal after booking; optional.
	StageID  int64   `json:"stage_id,omitempty"`
	LabelIDs []int64 `json:"label_ids,omitempty"`
}

// BookingSeller is a person who takes meetings (table booking_sellers).
type BookingSeller struct {
	ID              string `json:"id"`
	CompanyID       string `json:"-"`
	Name            string `json:"name"`
	Email           string `json:"email"`
	PipedriveUserID int64  `json:"pipedrive_user_id"`
	// Hours: weekday ("0" = Sunday) to [start, end] pairs "HH:MM", São Paulo time.
	Hours  map[string][][2]string `json:"hours"`
	Active bool                   `json:"active"`
}

// ResponseBooking is the meeting of a response, as the dashboard sees it.
type ResponseBooking struct {
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Seller    string    `json:"seller"`
	MeetURL   string    `json:"meet_url,omitempty"`
	Status    string    `json:"status"` // pending, success, failed
	LastError string    `json:"last_error,omitempty"`
}
