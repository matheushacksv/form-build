package booking

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"form/internal/integrations"
	"form/internal/models"

	"github.com/jackc/pgx/v5"
)

// job is one booking being carried to Pipedrive.
type job struct {
	id         string
	attempts   int
	t          *target
	seller     seller
	start, end time.Time
	token      string // company Pipedrive token
	meetURL    string
	activityID int64
}

var placeholder = regexp.MustCompile(`\{[a-z][a-z0-9_]{0,63}\}`)

// stepError is a failure of the Pipedrive side. Permanent ones are not retried.
type stepError struct {
	err       error
	permanent bool
}

func (e stepError) Error() string { return e.err.Error() }
func (e stepError) Unwrap() error { return e.err }

func isPermanent(err error) bool {
	var se stepError
	if errors.As(err, &se) {
		return se.permanent
	}
	return integrations.IsPermanent(err)
}

// process creates what the booking still lacks: the Meet room, the Pipedrive activity and
// the deal update. Each step is saved as soon as it is done, so a retry resumes where it
// stopped and never creates the activity twice. wait is how long to wait for the deal of
// the response (the delivery worker creates it in background).
//
// No database transaction is open here: the room and Pipedrive calls can be slow.
func (s *Service) process(ctx context.Context, j *job, wait time.Duration) error {
	if j.activityID == 0 {
		if j.meetURL == "" && s.Google.Allowed(j.t.CompanyID) {
			// A room that fails does not hold the meeting: it goes without a link, and the
			// seller adds one from the activity.
			url, err := s.Google.CreateRoom(ctx, j.t.CompanyID, j.seller.Email)
			if err != nil {
				log.Printf("booking: Meet room for booking %s failed: %v", j.id, err)
			} else if _, err := s.Pool.Exec(ctx, `UPDATE bookings SET meet_url=$2 WHERE id=$1`, j.id, url); err != nil {
				return err
			} else {
				j.meetURL = url
			}
		}
	}
	deal, err := s.waitDeal(ctx, j.t.ResponseID, wait)
	if err != nil {
		return err
	}
	if j.activityID == 0 {
		res, err := s.Pipedrive.Call(ctx, j.token, "POST", "activities", s.activityBody(j, deal))
		if err != nil {
			return err
		}
		data, _ := res["data"].(map[string]any)
		id, ok := integrations.PositiveID(data["id"])
		if !ok {
			return errors.New("Pipedrive activity response had no id")
		}
		// Saved at once: whatever fails next, a retry must not create the meeting again.
		if _, err := s.Pool.Exec(ctx, `UPDATE bookings SET pipedrive_activity_id=$2 WHERE id=$1`, j.id, id); err != nil {
			return err
		}
		j.activityID = id
	}
	return s.updateDeal(ctx, j, deal.dealID)
}

type dealInfo struct {
	dealID, personID int64
	config           map[string]any // of the Pipedrive integration that created it
}

// waitDeal returns the deal created for the response by its Pipedrive delivery, waiting up
// to wait for a delivery that is still pending.
func (s *Service) waitDeal(ctx context.Context, responseID string, wait time.Duration) (dealInfo, error) {
	deadline := time.Now().Add(wait)
	for {
		rows, err := s.Pool.Query(ctx, `SELECT d.status, d.pipedrive_deal_id, d.pipedrive_person_id, i.config
			FROM integration_deliveries d JOIN form_integrations i ON i.id=d.integration_id
			WHERE d.response_id=$1 AND i.kind='pipedrive' ORDER BY d.created_at`, responseID)
		if err != nil {
			return dealInfo{}, err
		}
		pending := false
		var found *dealInfo
		for rows.Next() {
			var status string
			var deal, person *int64
			var raw []byte
			if err := rows.Scan(&status, &deal, &person, &raw); err != nil {
				rows.Close()
				return dealInfo{}, err
			}
			if status == "pending" {
				pending = true
			}
			if deal != nil && person != nil && found == nil {
				found = &dealInfo{dealID: *deal, personID: *person}
				_ = json.Unmarshal(raw, &found.config)
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return dealInfo{}, err
		}
		if found != nil {
			return *found, nil
		}
		if !pending {
			return dealInfo{}, stepError{errors.New("the Pipedrive deal of this response does not exist"), true}
		}
		if !time.Now().Add(s.DealPoll).Before(deadline) {
			return dealInfo{}, stepError{errors.New("the Pipedrive deal is not created yet"), false}
		}
		select {
		case <-ctx.Done():
			return dealInfo{}, ctx.Err()
		case <-time.After(s.DealPoll):
		}
	}
}

// activityBody is the Pipedrive meeting. due_time goes in UTC, how Pipedrive stores it:
// each user sees it in their own zone. The attendee is the lead: the calendar sync sends
// them the invitation.
func (s *Service) activityBody(j *job, deal dealInfo) map[string]any {
	utc := j.start.UTC()
	minutes := int(j.end.Sub(j.start) / time.Minute)
	mapped := integrations.MappedFields(deal.config)
	text := func(target string) string {
		id := mapped[target]
		return strings.TrimSpace(j.t.answerText(id))
	}
	subject := j.t.fill(j.t.Config.Subject)
	if subject == "" {
		subject = j.t.Title
	}
	var note strings.Builder
	note.WriteString("Agendado pelo formulário: " + html.EscapeString(j.t.Title))
	if phone := text("person.phone"); phone != "" {
		note.WriteString("<br>Telefone: " + html.EscapeString(phone))
	}
	if j.meetURL != "" {
		note.WriteString("<br>Reunião: " + html.EscapeString(j.meetURL))
	}
	body := map[string]any{
		"subject":      subject,
		"type":         "meeting",
		"owner_id":     j.seller.PipedriveUserID,
		"deal_id":      deal.dealID,
		"participants": []map[string]any{{"person_id": deal.personID, "primary": true}},
		"due_date":     utc.Format("2006-01-02"),
		"due_time":     utc.Format("15:04"),
		"duration":     fmt.Sprintf("%02d:%02d", minutes/60, minutes%60),
		"busy":         true,
		"note":         note.String(),
	}
	if email := text("person.email"); email != "" {
		body["attendees"] = []map[string]any{{"email": email, "name": text("person.name"), "person_id": deal.personID}}
	}
	if j.meetURL != "" {
		body["location"] = map[string]any{"value": j.meetURL}
	}
	return body
}

// updateDeal moves the deal to the configured stage, adds our labels to the ones it has
// (the PATCH replaces the whole list) and gives it to the seller.
func (s *Service) updateDeal(ctx context.Context, j *job, dealID int64) error {
	cfg := j.t.Config
	patch := map[string]any{"owner_id": j.seller.PipedriveUserID}
	if cfg.StageID > 0 {
		patch["stage_id"] = cfg.StageID
	}
	if len(cfg.LabelIDs) > 0 {
		res, err := s.Pipedrive.Call(ctx, j.token, "GET", fmt.Sprintf("deals/%d", dealID), nil)
		if err != nil {
			return err
		}
		data, _ := res["data"].(map[string]any)
		labels := []int64{}
		if list, ok := data["label_ids"].([]any); ok {
			for _, v := range list {
				if id, ok := integrations.PositiveID(v); ok {
					labels = append(labels, id)
				}
			}
		}
		for _, id := range cfg.LabelIDs {
			if !slices.Contains(labels, id) {
				labels = append(labels, id)
			}
		}
		patch["label_ids"] = labels
	}
	_, err := s.Pipedrive.Call(ctx, j.token, "PATCH", fmt.Sprintf("deals/%d", dealID), patch)
	return err
}

// finish stores the outcome. retryIn applies to pending.
func (s *Service) finish(ctx context.Context, j *job, status, lastErr string, retryIn time.Duration) {
	var msg any
	if lastErr != "" {
		msg = lastErr
	}
	_, err := s.Pool.Exec(ctx, `UPDATE bookings SET status=$2, last_error=$3, attempts=$4, next_attempt_at=now()+$5::interval WHERE id=$1`,
		j.id, status, msg, j.attempts, fmt.Sprintf("%f seconds", retryIn.Seconds()))
	if err != nil {
		log.Printf("booking: saving the result of booking %s: %v", j.id, err)
	}
}

// Start retries pending bookings until ctx ends.
func (s *Service) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for ctx.Err() == nil {
				done, err := s.RetryOne(ctx)
				if err != nil {
					log.Printf("booking retry: %v", err)
					break
				}
				if !done {
					break
				}
			}
		}
	}
}

// RetryOne claims one due pending booking and tries it again; false when none is due.
func (s *Service) RetryOne(ctx context.Context) (bool, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	var j job
	var responseID string
	err = tx.QueryRow(ctx, `SELECT b.id::text, b.response_id::text, b.attempts, b.start_at, b.end_at, b.meet_url, coalesce(b.pipedrive_activity_id,0),
			s.id::text, s.name, s.email, s.pipedrive_user_id
		FROM bookings b JOIN booking_sellers s ON s.id=b.seller_id
		WHERE b.status='pending' AND b.next_attempt_at <= now() ORDER BY b.next_attempt_at LIMIT 1 FOR UPDATE OF b SKIP LOCKED`).
		Scan(&j.id, &responseID, &j.attempts, &j.start, &j.end, &j.meetURL, &j.activityID, &j.seller.ID, &j.seller.Name, &j.seller.Email, &j.seller.PipedriveUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	j.attempts++
	if _, err := tx.Exec(ctx, `UPDATE bookings SET attempts=$2, next_attempt_at=now()+$3::interval WHERE id=$1`, j.id, j.attempts, fmt.Sprintf("%d seconds", int(lease.Seconds()))); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	t, err := s.load(ctx, responseID)
	if err == nil {
		j.t = t
		j.token, err = s.Pipedrive.PipedriveToken(ctx, t.CompanyID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && j.token == "") {
			err = stepError{errors.New("Pipedrive não conectado"), true}
		}
	}
	if err == nil {
		err = s.process(ctx, &j, 0)
	}
	switch {
	case err == nil:
		s.finish(ctx, &j, "success", "", 0)
	case isPermanent(err) || j.attempts >= maxAttempts:
		s.finish(ctx, &j, "failed", err.Error(), 0)
	default:
		s.finish(ctx, &j, "pending", err.Error(), integrations.RetryDelay(j.attempts))
	}
	return true, nil
}

// Answer text -----------------------------------------------------------------------

func (t *target) field(id string) *models.Field {
	for i := range t.Fields {
		if t.Fields[i].ID == id {
			return &t.Fields[i]
		}
	}
	return nil
}

// answerText is the answer of a field as plain text; choices read as their labels.
func (t *target) answerText(id string) string {
	if id == "" {
		return ""
	}
	value, ok := t.Answers[id]
	if !ok {
		return ""
	}
	var f *models.Field
	if f = t.field(id); f == nil {
		f = &models.Field{}
	}
	label := func(v string) string {
		for _, o := range f.Options {
			if o.Value == v {
				return o.Label
			}
		}
		return v
	}
	var parts []string
	switch v := value.(type) {
	case string:
		parts = []string{label(v)}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, label(s))
			} else {
				parts = append(parts, fmt.Sprint(item))
			}
		}
	case []string:
		for _, s := range v {
			parts = append(parts, label(s))
		}
	case bool:
		if v {
			return "Sim"
		}
		return "Não"
	case nil:
	default:
		return fmt.Sprint(v)
	}
	return strings.Join(parts, ", ")
}

// fill replaces {field_id} with the answer; unknown or empty ones become "".
func (t *target) fill(template string) string {
	return strings.TrimSpace(placeholder.ReplaceAllStringFunc(template, func(m string) string {
		return t.answerText(m[1 : len(m)-1])
	}))
}

// Ending choice and the offer -----------------------------------------------------------

// PickEnding is the ending a respondent sees: the first variant whose condition matches the
// cleaned answers (plus the score level, when scored), else the default. Same order as
// pickEnding in web/src/lib/ending.ts.
func PickEnding(live *models.FormVersion, cleaned map[string]any, score *models.Score) models.Ending {
	answers := make(map[string]any, len(cleaned)+1)
	for k, v := range cleaned {
		answers[k] = v
	}
	if score != nil {
		answers[models.ScoreField] = string(score.Level)
	}
	for _, v := range live.Endings {
		if v.Condition != nil && models.EvaluateCondition(v.Condition, answers) {
			return v.Ending
		}
	}
	return live.Ending
}

// Offer returns the token that opens the calendar for a fresh response, or "" when its
// ending does not offer one or the form cannot book yet.
func (s *Service) Offer(ctx context.Context, live *models.FormVersion, cleaned map[string]any, score *models.Score, responseID string) string {
	ending := PickEnding(live, cleaned, score)
	if (ending.Type != "" && ending.Type != models.EndingMessage) || !ending.Booking.Allows(score) {
		return ""
	}
	r, err := s.Readiness(ctx, live.FormID)
	if err != nil {
		log.Printf("booking: readiness of form %s: %v", live.FormID, err)
		return ""
	}
	if !r.HasConfig || !r.Connection || !r.Integration || !r.ActiveSeller {
		return ""
	}
	return s.Signer.Issue(responseID, s.Now())
}
