// Package booking lets a lead pick a meeting time on the ending screen. It follows the
// agenda module of lp-desafio: busy time comes from Google, open Pipedrive activities and
// our own bookings; the meeting becomes a Pipedrive activity, and Pipedrive's calendar
// sync (never this code) creates the Google event.
package booking

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"form/internal/integrations"
	"form/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// maxAttempts is how many times the Pipedrive side of a booking is tried, the first one
// being the request itself.
const maxAttempts = 6

// lease keeps the background loop away from a booking someone is working on.
const lease = 5 * time.Minute

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrNotOffered   = errors.New("booking not available")
	ErrSlotTaken    = errors.New("slot taken")
	ErrUnavailable  = errors.New("booking could not be confirmed")
)

// AlreadyBooked carries the meeting the response already has.
type AlreadyBooked struct{ Booking Confirmation }

func (AlreadyBooked) Error() string { return "already booked" }

// Confirmation is a meeting as the lead sees it.
type Confirmation struct {
	StartAt time.Time `json:"start_at"`
	EndAt   time.Time `json:"end_at"`
	Seller  string    `json:"seller"`
	MeetURL string    `json:"meet_url,omitempty"`
}

type Service struct {
	Pool      *pgxpool.Pool
	Google    *Google // nil: Google is off
	Pipedrive *integrations.Service
	Signer    *Signer

	// Now, DealWait and DealPoll are fields for tests.
	Now      func() time.Time
	DealWait time.Duration // how long a booking waits for the deal of its response
	DealPoll time.Duration

	cacheMu sync.Mutex
	cache   map[string]cachedBusy
}

type cachedBusy struct {
	busy    []Interval
	expires time.Time
}

func New(pool *pgxpool.Pool, google *Google, pipedrive *integrations.Service, signer *Signer) *Service {
	return &Service{Pool: pool, Google: google, Pipedrive: pipedrive, Signer: signer, Now: time.Now,
		DealWait: 10 * time.Second, DealPoll: 300 * time.Millisecond, cache: map[string]cachedBusy{}}
}

// target is everything about the response being booked.
type target struct {
	ResponseID, FormID, CompanyID, Title string
	Answers                              map[string]any
	Fields                               []models.Field
	Config                               models.BookingConfig
}

func (s *Service) load(ctx context.Context, responseID string) (*target, error) {
	if !uuidPattern.MatchString(responseID) {
		return nil, ErrInvalidToken
	}
	t := &target{ResponseID: responseID}
	err := s.Pool.QueryRow(ctx, `SELECT r.form_id::text, f.company_id::text, v.title, r.answers, v.fields, b.config
		FROM responses r JOIN forms f ON f.id=r.form_id JOIN form_versions v ON v.id=r.version_id
		LEFT JOIN form_booking b ON b.form_id=f.id WHERE r.id=$1`, responseID).Scan(&t.FormID, &t.CompanyID, &t.Title, &t.Answers, &t.Fields, &t.Config)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	if t.Config.Minutes == 0 {
		return nil, ErrNotOffered
	}
	return t, nil
}

type seller struct {
	ID, Name, Email string
	PipedriveUserID int64
	Hours           Hours
}

// sellers lists the active sellers of the setup, fewest meetings in the last 7 days and
// ahead first, then by id.
func (s *Service) sellers(ctx context.Context, t *target) ([]seller, error) {
	rows, err := s.Pool.Query(ctx, `SELECT s.id::text, s.name, s.email, s.pipedrive_user_id, s.hours
		FROM booking_sellers s LEFT JOIN bookings b ON b.seller_id=s.id AND b.start_at >= $3
		WHERE s.company_id=$1 AND s.active AND s.id = ANY($2::uuid[])
		GROUP BY s.id ORDER BY count(b.id), s.id`, t.CompanyID, validUUIDs(t.Config.SellerIDs), s.Now().AddDate(0, 0, -7))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []seller
	for rows.Next() {
		var x seller
		if err := rows.Scan(&x.ID, &x.Name, &x.Email, &x.PipedriveUserID, &x.Hours); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// window is the calendar the lead can choose from.
func (s *Service) window(t *target) (days []time.Time, from, to time.Time) {
	from = s.Now()
	days = BusinessDays(from.In(Location), t.Config.Days)
	return days, from, days[len(days)-1].AddDate(0, 0, 1)
}

// externalBusy is the busy time of a seller in Google and in Pipedrive, read in parallel.
// Each knows what the other does not: Google has personal events created straight there,
// Pipedrive has a "call at 4pm" that is no event. useCache is for the listing only: a
// booking always reads fresh, so a stale value never becomes two meetings.
func (s *Service) externalBusy(ctx context.Context, t *target, x seller, token string, useCache bool) ([]Interval, error) {
	days, from, to := s.window(t)
	key := fmt.Sprintf("%s|%d", x.ID, len(days))
	if useCache {
		s.cacheMu.Lock()
		c, ok := s.cache[key]
		s.cacheMu.Unlock()
		if ok && s.Now().Before(c.expires) {
			return c.busy, nil
		}
	}
	var wg sync.WaitGroup
	var pipe, goog []Interval
	var pipeErr, googErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		pipe, pipeErr = s.pipedriveBusy(ctx, token, x.PipedriveUserID, days[0], days[len(days)-1], time.Duration(t.Config.Minutes)*time.Minute)
	}()
	go func() {
		defer wg.Done()
		if s.Google.Allowed(t.CompanyID) {
			goog, googErr = s.Google.Busy(ctx, t.CompanyID, x.Email, from, to)
		}
	}()
	wg.Wait()
	if err := errors.Join(pipeErr, googErr); err != nil {
		return nil, err
	}
	busy := append(pipe, goog...)
	if useCache {
		s.cacheMu.Lock()
		s.cache[key] = cachedBusy{busy, s.Now().Add(60 * time.Second)}
		s.cacheMu.Unlock()
	}
	return busy, nil
}

// pipedriveBusy reads the open activities of a user. Only those with a time and the busy
// flag count: cadence tasks come without a time and as free, and counting them would leave
// a seller with a full queue without any slot. Without a duration an activity takes one
// meeting length: a "call at 4pm" blocks 4pm, not the day.
func (s *Service) pipedriveBusy(ctx context.Context, token string, userID int64, first, last time.Time, fallback time.Duration) ([]Interval, error) {
	// due_date is UTC: Brasília evening is already the next day there.
	path := fmt.Sprintf("../v1/activities?user_id=%d&start_date=%s&end_date=%s&done=0&limit=500",
		userID, first.Format("2006-01-02"), last.AddDate(0, 0, 1).Format("2006-01-02"))
	res, err := s.Pipedrive.Call(ctx, token, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	data, _ := res["data"].([]any)
	var out []Interval
	for _, raw := range data {
		a, _ := raw.(map[string]any)
		date, _ := a["due_date"].(string)
		clock, _ := a["due_time"].(string)
		if busy, _ := a["busy_flag"].(bool); !busy || clock == "" || date == "" {
			continue
		}
		start, err := time.Parse("2006-01-02 15:04", date+" "+clock[:min(len(clock), 5)])
		if err != nil {
			continue
		}
		length := fallback
		if d, _ := a["duration"].(string); d != "" {
			var h, m int
			if _, err := fmt.Sscanf(d, "%d:%d", &h, &m); err == nil && h*60+m > 0 {
				length = time.Duration(h*60+m) * time.Minute
			}
		}
		out = append(out, Interval{start, start.Add(length)})
	}
	return out, nil
}

// ownBusy is what our own bookings take from a seller.
func (s *Service) ownBusy(ctx context.Context, sellerID string) ([]Interval, error) {
	rows, err := s.Pool.Query(ctx, `SELECT start_at, end_at FROM bookings WHERE seller_id=$1 AND end_at > $2`, sellerID, s.Now())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Interval
	for rows.Next() {
		var b Interval
		if err := rows.Scan(&b.Start, &b.End); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Service) sellerSlots(ctx context.Context, t *target, x seller, token string, useCache bool) ([]time.Time, error) {
	external, err := s.externalBusy(ctx, t, x, token, useCache)
	if err != nil {
		return nil, err
	}
	own, err := s.ownBusy(ctx, x.ID)
	if err != nil {
		return nil, err
	}
	days, _, _ := s.window(t)
	notBefore := s.Now().Add(time.Duration(t.Config.NoticeHours) * time.Hour)
	return FreeSlots(x.Hours, append(external, own...), days, time.Duration(t.Config.Minutes)*time.Minute, notBefore), nil
}

// open reads the token and the response behind it; a response that already booked gets
// AlreadyBooked with its meeting.
func (s *Service) open(ctx context.Context, token string) (*target, string, error) {
	id, ok := s.Signer.Verify(token, s.Now())
	if !ok {
		return nil, "", ErrInvalidToken
	}
	t, err := s.load(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if c, found, err := s.existing(ctx, id); err != nil {
		return nil, "", err
	} else if found {
		return nil, "", AlreadyBooked{c}
	}
	conn, err := s.Pipedrive.PipedriveToken(ctx, t.CompanyID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, "", err
	}
	if conn == "" {
		return nil, "", ErrNotOffered
	}
	return t, conn, nil
}

func (s *Service) existing(ctx context.Context, responseID string) (Confirmation, bool, error) {
	var c Confirmation
	err := s.Pool.QueryRow(ctx, `SELECT b.start_at, b.end_at, s.name, b.meet_url FROM bookings b JOIN booking_sellers s ON s.id=b.seller_id WHERE b.response_id=$1`, responseID).Scan(&c.StartAt, &c.EndAt, &c.Seller, &c.MeetURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, false, nil
	}
	return c, err == nil, err
}

// Slots is the union of the free times of the active sellers of the response's form.
// A seller that cannot be read is logged and left out.
func (s *Service) Slots(ctx context.Context, token string) (minutes int, slots []time.Time, err error) {
	t, conn, err := s.open(ctx, token)
	if err != nil {
		return 0, nil, err
	}
	sellers, err := s.sellers(ctx, t)
	if err != nil {
		return 0, nil, err
	}
	results := make([][]time.Time, len(sellers))
	var wg sync.WaitGroup
	for i, x := range sellers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := s.sellerSlots(ctx, t, x, conn, true)
			if err != nil {
				log.Printf("booking: reading the calendar of seller %s failed: %v", x.ID, err)
				return
			}
			results[i] = got
		}()
	}
	wg.Wait()
	seen := map[int64]bool{}
	slots = []time.Time{}
	for _, list := range results {
		for _, at := range list {
			if !seen[at.Unix()] {
				seen[at.Unix()] = true
				slots = append(slots, at)
			}
		}
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Before(slots[j]) })
	return t.Config.Minutes, slots, nil
}

// Book reserves start for the response with the least loaded seller that is free then, and
// creates the meeting in Pipedrive.
func (s *Service) Book(ctx context.Context, token string, start time.Time) (*Confirmation, error) {
	t, conn, err := s.open(ctx, token)
	if err != nil {
		return nil, err
	}
	sellers, err := s.sellers(ctx, t)
	if err != nil {
		return nil, err
	}
	end := start.Add(time.Duration(t.Config.Minutes) * time.Minute)
	var picked *seller
	var bookingID string
	for _, x := range sellers {
		free, err := s.sellerSlots(ctx, t, x, conn, false)
		if err != nil {
			log.Printf("booking: reading the calendar of seller %s failed: %v", x.ID, err)
			continue
		}
		if !hasTime(free, start) {
			continue
		}
		id, err := s.reserve(ctx, t.ResponseID, x.ID, start, end)
		if errors.Is(err, errConflict) {
			continue
		}
		if err != nil {
			return nil, err
		}
		picked, bookingID = &x, id
		break
	}
	if picked == nil {
		return nil, ErrSlotTaken
	}

	// The meeting is ours now. Finish it even if the lead gives up waiting.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 60*time.Second)
	defer cancel()
	j := &job{id: bookingID, attempts: 1, t: t, seller: *picked, start: start, end: end, token: conn}
	err = s.process(ctx, j, s.DealWait)
	switch {
	case err == nil:
		s.finish(ctx, j, "success", "", 0)
	case j.activityID == 0 && isPermanent(err):
		// Without the activity the meeting does not exist for the seller, in Pipedrive or in
		// their calendar. Undo so the time returns to the grid and the lead can try again.
		log.Printf("booking: undoing booking %s, Pipedrive refused it: %v", bookingID, err)
		if _, derr := s.Pool.Exec(ctx, `DELETE FROM bookings WHERE id=$1`, bookingID); derr != nil {
			log.Printf("booking: undo %s: %v", bookingID, derr)
		}
		return nil, ErrUnavailable
	case isPermanent(err):
		log.Printf("booking: booking %s kept with an error: %v", bookingID, err)
		s.finish(ctx, j, "failed", err.Error(), 0)
	default:
		log.Printf("booking: booking %s will be retried: %v", bookingID, err)
		s.finish(ctx, j, "pending", err.Error(), integrations.RetryDelay(j.attempts))
	}
	return &Confirmation{StartAt: start, EndAt: end, Seller: picked.Name, MeetURL: j.meetURL}, nil
}

func hasTime(list []time.Time, at time.Time) bool {
	for _, t := range list {
		if t.Equal(at) {
			return true
		}
	}
	return false
}

var errConflict = errors.New("time taken")

// reserve inserts the booking under a lock on the seller row. The lock plus the overlap
// check is what keeps two meetings apart: forms differ in meeting length, so the
// unique (seller, start) index alone cannot.
func (s *Service) reserve(ctx context.Context, responseID, sellerID string, start, end time.Time) (string, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	var active bool
	if err := tx.QueryRow(ctx, `SELECT active FROM booking_sellers WHERE id=$1 FOR UPDATE`, sellerID).Scan(&active); err != nil || !active {
		return "", errConflict
	}
	var overlap bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bookings WHERE seller_id=$1 AND start_at < $3 AND end_at > $2)`, sellerID, start, end).Scan(&overlap); err != nil {
		return "", err
	}
	if overlap {
		return "", errConflict
	}
	var id string
	// attempts 1 and a lease: the request itself is the first attempt, and the background
	// loop must not pick the booking up while it is still working.
	err = tx.QueryRow(ctx, `INSERT INTO bookings(response_id, seller_id, start_at, end_at, attempts, next_attempt_at)
		VALUES($1,$2,$3,$4,1,now()+$5::interval) RETURNING id::text`, responseID, sellerID, start, end, fmt.Sprintf("%d seconds", int(lease.Seconds()))).Scan(&id)
	if code, constraint := pgCode(err); code == "23505" {
		if constraint == "bookings_response_id_key" {
			c, found, cerr := s.existing(ctx, responseID)
			if cerr == nil && found {
				return "", AlreadyBooked{c}
			}
		}
		return "", errConflict
	}
	if err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}
