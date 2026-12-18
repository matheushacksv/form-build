package booking

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"form/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("pipedrive user already has a seller")
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

const sellerColumns = `id::text, name, email, pipedrive_user_id, hours, active`

func scanSeller(row pgx.Row) (models.BookingSeller, error) {
	var x models.BookingSeller
	err := row.Scan(&x.ID, &x.Name, &x.Email, &x.PipedriveUserID, &x.Hours, &x.Active)
	if x.Hours == nil {
		x.Hours = Hours{}
	}
	return x, err
}

func pgCode(err error) (code, constraint string) {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		return pg.Code, pg.ConstraintName
	}
	return "", ""
}

// ListSellers returns every seller of the company, active first by name.
func (s *Service) ListSellers(ctx context.Context, companyID string) ([]models.BookingSeller, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+sellerColumns+` FROM booking_sellers WHERE company_id=$1 ORDER BY active DESC, lower(name), id`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.BookingSeller{}
	for rows.Next() {
		x, err := scanSeller(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// CreateSeller stores a validated seller (see ValidateSeller).
func (s *Service) CreateSeller(ctx context.Context, companyID string, x *models.BookingSeller) error {
	got, err := scanSeller(s.Pool.QueryRow(ctx,
		`INSERT INTO booking_sellers(company_id,name,email,pipedrive_user_id,hours,active) VALUES($1,$2,$3,$4,$5,$6) RETURNING `+sellerColumns,
		companyID, x.Name, x.Email, x.PipedriveUserID, x.Hours, x.Active))
	if code, _ := pgCode(err); code == "23505" {
		return ErrDuplicate
	}
	if err != nil {
		return err
	}
	*x = got
	return nil
}

// UpdateSeller replaces a seller of the company.
func (s *Service) UpdateSeller(ctx context.Context, companyID string, x *models.BookingSeller) error {
	if !uuidPattern.MatchString(x.ID) {
		return ErrNotFound
	}
	got, err := scanSeller(s.Pool.QueryRow(ctx,
		`UPDATE booking_sellers SET name=$3,email=$4,pipedrive_user_id=$5,hours=$6,active=$7 WHERE id=$1 AND company_id=$2 RETURNING `+sellerColumns,
		x.ID, companyID, x.Name, x.Email, x.PipedriveUserID, x.Hours, x.Active))
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if code, _ := pgCode(err); code == "23505" {
		return ErrDuplicate
	}
	if err != nil {
		return err
	}
	*x = got
	return nil
}

// DeleteSeller removes a seller; one that already has meetings is deactivated instead
// (deactivated = true) because the meetings keep pointing at it.
func (s *Service) DeleteSeller(ctx context.Context, companyID, id string) (deactivated bool, err error) {
	if !uuidPattern.MatchString(id) {
		return false, ErrNotFound
	}
	tag, err := s.Pool.Exec(ctx, `DELETE FROM booking_sellers WHERE id=$1 AND company_id=$2`, id, companyID)
	if code, _ := pgCode(err); code == "23503" {
		_, err = s.Pool.Exec(ctx, `UPDATE booking_sellers SET active=false WHERE id=$1 AND company_id=$2`, id, companyID)
		return true, err
	}
	if err == nil && tag.RowsAffected() == 0 {
		return false, ErrNotFound
	}
	return false, err
}

// ValidateSeller normalizes the seller (trimmed text, sorted hours) and returns the
// problems as "seller.<field>: <message>".
func ValidateSeller(x *models.BookingSeller) []string {
	var errs []string
	add := func(field, format string, args ...any) {
		errs = append(errs, "seller."+field+": "+fmt.Sprintf(format, args...))
	}
	x.Name = strings.TrimSpace(x.Name)
	if n := utf8.RuneCountInString(x.Name); n < 1 || n > 120 {
		add("name", "must have 1 to 120 characters")
	}
	x.Email = strings.TrimSpace(x.Email)
	if a, err := mail.ParseAddress(x.Email); err != nil || a.Address != x.Email || len(x.Email) > 254 {
		add("email", "must be a valid email")
	}
	if x.PipedriveUserID <= 0 {
		add("pipedrive_user_id", "must be a positive id")
	}
	if x.Hours == nil {
		x.Hours = Hours{}
	}
	days := make([]string, 0, len(x.Hours))
	for day := range x.Hours {
		days = append(days, day)
	}
	sort.Strings(days)
	for _, day := range days {
		spans := x.Hours[day]
		path := "hours[" + day + "]"
		if len(day) != 1 || day[0] < '0' || day[0] > '6' {
			add("hours", "%s: weekday must be 0 (Sunday) to 6 (Saturday)", path)
			continue
		}
		if len(spans) > 10 {
			add(path, "at most 10 periods per day")
			continue
		}
		valid := true
		for i, span := range spans {
			from, ok1 := parseClock(span[0])
			to, ok2 := parseClock(span[1])
			switch {
			case !ok1 || !ok2:
				add(path, "period %d: times must be HH:MM", i+1)
				valid = false
			case from >= to:
				add(path, "period %d: start must be before end", i+1)
				valid = false
			}
		}
		if !valid {
			continue
		}
		sorted := slices.Clone(spans)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i][0] < sorted[j][0] })
		for i := 1; i < len(sorted); i++ {
			if sorted[i][0] < sorted[i-1][1] {
				add(path, "periods overlap")
				break
			}
		}
		x.Hours[day] = sorted
		if len(sorted) == 0 {
			delete(x.Hours, day)
		}
	}
	return errs
}

// GetConfig returns the booking setup of a form, nil when it has none. Sellers that no
// longer exist are dropped from the list.
func (s *Service) GetConfig(ctx context.Context, formID, companyID string) (*models.BookingConfig, error) {
	var cfg models.BookingConfig
	err := s.Pool.QueryRow(ctx, `SELECT b.config FROM form_booking b JOIN forms f ON f.id=b.form_id WHERE b.form_id=$1 AND f.company_id=$2`, formID, companyID).Scan(&cfg)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var alive []string
	if len(cfg.SellerIDs) > 0 {
		rows, err := s.Pool.Query(ctx, `SELECT id::text FROM booking_sellers WHERE company_id=$1 AND id = ANY($2::uuid[])`, companyID, validUUIDs(cfg.SellerIDs))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		exists := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			exists[id] = true
		}
		for _, id := range cfg.SellerIDs {
			if exists[id] {
				alive = append(alive, id)
			}
		}
	}
	cfg.SellerIDs = alive
	if cfg.SellerIDs == nil {
		cfg.SellerIDs = []string{}
	}
	return &cfg, nil
}

func validUUIDs(ids []string) []string {
	out := []string{}
	for _, id := range ids {
		if uuidPattern.MatchString(id) {
			out = append(out, id)
		}
	}
	return out
}

// ValidateConfig returns the problems of a booking setup as "booking.<field>: <message>".
// It also checks the sellers belong to the company.
func (s *Service) ValidateConfig(ctx context.Context, companyID string, cfg *models.BookingConfig) ([]string, error) {
	var errs []string
	add := func(field, format string, args ...any) {
		errs = append(errs, "booking."+field+": "+fmt.Sprintf(format, args...))
	}
	if n := len(cfg.SellerIDs); n < 1 || n > 50 {
		add("seller_ids", "choose 1 to 50 sellers")
	} else {
		ids := validUUIDs(cfg.SellerIDs)
		unique := slices.Clone(ids)
		slices.Sort(unique)
		unique = slices.Compact(unique)
		var found int
		if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM booking_sellers WHERE company_id=$1 AND id = ANY($2::uuid[])`, companyID, unique).Scan(&found); err != nil {
			return nil, err
		}
		if len(ids) != n || len(unique) != n || found != n {
			add("seller_ids", "every seller must exist in this company, once")
		}
	}
	if cfg.Minutes < 10 || cfg.Minutes > 240 {
		add("minutes", "must be between 10 and 240")
	}
	if cfg.Days < 1 || cfg.Days > 30 {
		add("days", "must be between 1 and 30")
	}
	if cfg.NoticeHours < 0 || cfg.NoticeHours > 168 {
		add("notice_hours", "must be between 0 and 168")
	}
	cfg.Subject = strings.TrimSpace(cfg.Subject)
	if n := utf8.RuneCountInString(cfg.Subject); n < 1 || n > 200 {
		add("subject", "must have 1 to 200 characters")
	}
	if cfg.StageID < 0 {
		add("stage_id", "must be 0 or more")
	}
	if len(cfg.LabelIDs) > 20 {
		add("label_ids", "at most 20 labels")
	} else if slices.ContainsFunc(cfg.LabelIDs, func(id int64) bool { return id <= 0 }) {
		add("label_ids", "must be positive ids")
	}
	return errs, nil
}

// SaveConfig stores a validated setup for the form.
func (s *Service) SaveConfig(ctx context.Context, formID string, cfg *models.BookingConfig) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO form_booking(form_id,config) VALUES($1,$2) ON CONFLICT(form_id) DO UPDATE SET config=EXCLUDED.config,updated_at=now()`, formID, cfg)
	return err
}

// Readiness is what a form still needs before its ending can offer meetings.
type Readiness struct {
	HasConfig, Connection, Integration, ActiveSeller bool
}

// Readiness checks, for one form: a setup, the company's Pipedrive connection, an enabled
// Pipedrive integration on the form and an active seller in the setup.
func (s *Service) Readiness(ctx context.Context, formID string) (Readiness, error) {
	var r Readiness
	err := s.Pool.QueryRow(ctx, `SELECT b.form_id IS NOT NULL,
		EXISTS(SELECT 1 FROM company_integrations ci WHERE ci.company_id=f.company_id AND ci.kind='pipedrive'),
		EXISTS(SELECT 1 FROM form_integrations fi WHERE fi.form_id=f.id AND fi.kind='pipedrive' AND fi.enabled),
		EXISTS(SELECT 1 FROM booking_sellers s, jsonb_array_elements_text(coalesce(b.config->'seller_ids','[]')) ids(id)
			WHERE s.id::text=ids.id AND s.company_id=f.company_id AND s.active)
		FROM forms f LEFT JOIN form_booking b ON b.form_id=f.id WHERE f.id=$1`, formID).Scan(&r.HasConfig, &r.Connection, &r.Integration, &r.ActiveSeller)
	return r, err
}

// Problems are codes for the dashboard: what keeps meetings from being offered.
func (s *Service) Problems(ctx context.Context, formID, companyID string) ([]string, error) {
	r, err := s.Readiness(ctx, formID)
	if err != nil {
		return nil, err
	}
	out := []string{}
	if !r.Connection {
		out = append(out, "no_pipedrive_connection")
	}
	if !r.Integration {
		out = append(out, "no_pipedrive_integration")
	}
	if !r.ActiveSeller {
		out = append(out, "no_active_seller")
	}
	if !s.Google.Allowed(companyID) {
		out = append(out, "google_off")
	}
	return out, nil
}
