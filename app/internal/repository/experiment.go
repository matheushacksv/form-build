package repository

import (
	"context"
	"encoding/json"
	"form/internal/models"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExperimentRepository struct{ pool *pgxpool.Pool }

func NewExperimentRepository(pool *pgxpool.Pool) *ExperimentRepository {
	return &ExperimentRepository{pool: pool}
}

func scanExperiment(row pgx.Row) (*models.Experiment, error) {
	x := &models.Experiment{MissingFields: []string{}}
	err := row.Scan(&x.ID, &x.Status, &x.DraftFormID, &x.AVersion, &x.BVersion, &x.Split, &x.Winner, &x.CreatedAt, &x.StartedAt, &x.EndedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return x, nil
}

const experimentColumns = `id::text,status,draft_form_id::text,a_version,b_version,split,winner,created_at,started_at,ended_at`

func (r *ExperimentRepository) List(ctx context.Context, formID, companyID string) (*models.Experiment, []models.Experiment, error) {
	if err := r.pool.QueryRow(ctx, `SELECT id FROM forms WHERE id=$1 AND company_id=$2 AND variant_of IS NULL`, formID, companyID).Scan(new(string)); err != nil {
		return nil, nil, mapError(err)
	}
	rows, err := r.pool.Query(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE form_id=$1 ORDER BY created_at DESC`, formID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var current *models.Experiment
	past := []models.Experiment{}
	for rows.Next() {
		x, e := scanExperiment(rows)
		if e != nil {
			return nil, nil, e
		}
		if x.Status != models.ExperimentEnded {
			current = x
		} else {
			past = append(past, *x)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	// Only now, with the rows closed: a query inside the loop would hold two connections.
	if current != nil {
		if err := r.fill(ctx, formID, current); err != nil {
			return nil, nil, err
		}
	}
	for i := range past {
		if err := r.fill(ctx, formID, &past[i]); err != nil {
			return nil, nil, err
		}
	}
	return current, past, nil
}

// fill adds the results, or what version B lacks while the test is being prepared.
func (r *ExperimentRepository) fill(ctx context.Context, formID string, x *models.Experiment) error {
	if x.Status == models.ExperimentDraft {
		x.MissingFields = r.missingFields(ctx, formID, *x.DraftFormID)
		return nil
	}
	rows, err := r.pool.Query(ctx, `WITH variants AS (SELECT 'a'::text variant UNION ALL SELECT 'b'), events AS (SELECT e.variant,count(DISTINCT e.session_id) FILTER(WHERE e.kind='view') views,count(DISTINCT e.session_id) FILTER(WHERE e.kind='start') starts FROM form_events e WHERE e.experiment_id=$1 GROUP BY e.variant), answers AS (SELECT r.variant,count(*) submits,count(*) FILTER(WHERE r.score_level='hot') hot,count(*) FILTER(WHERE EXISTS(SELECT 1 FROM bookings b WHERE b.response_id=r.id AND b.status<>'failed')) meetings FROM responses r WHERE r.experiment_id=$1 GROUP BY r.variant) SELECT v.variant,coalesce(e.views,0),coalesce(e.starts,0),coalesce(a.submits,0),coalesce(a.hot,0),coalesce(a.meetings,0) FROM variants v LEFT JOIN events e USING(variant) LEFT JOIN answers a USING(variant)`, x.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var variant string
		var s models.VariantStats
		if err := rows.Scan(&variant, &s.Views, &s.Starts, &s.Submits, &s.Hot, &s.Meetings); err != nil {
			return err
		}
		if variant == "a" {
			x.Results.A = s
		} else {
			x.Results.B = s
		}
	}
	return rows.Err()
}

var placeholderRE = regexp.MustCompile(`\{([^{}]+)\}`)

// missingFields lists the labels of questions an enabled integration uses and B lacks.
func (r *ExperimentRepository) missingFields(ctx context.Context, formID, draftID string) []string {
	var pubFields, draftFields []models.Field
	_ = r.pool.QueryRow(ctx, `SELECT fields FROM form_versions WHERE form_id=$1 AND version=(SELECT published_version FROM forms WHERE id=$1)`, formID).Scan(&pubFields)
	_ = r.pool.QueryRow(ctx, `SELECT fields FROM forms WHERE id=$1`, draftID).Scan(&draftFields)
	have := map[string]bool{}
	for _, f := range draftFields {
		have[f.ID] = true
	}
	need := map[string]bool{}
	rows, err := r.pool.Query(ctx, `SELECT config FROM form_integrations WHERE form_id=$1 AND enabled`, formID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			var c map[string]any
			if rows.Scan(&raw) != nil || json.Unmarshal(raw, &c) != nil {
				continue
			}
			for _, k := range []string{"name_field", "email_field", "phone_field"} {
				if id, ok := c[k].(string); ok && id != "" {
					need[id] = true
				}
			}
			if ms, ok := c["mappings"].([]any); ok {
				for _, m := range ms {
					obj, _ := m.(map[string]any)
					id, _ := obj["field_id"].(string)
					if id != "" && !strings.HasPrefix(id, "meta.") && !strings.HasPrefix(id, "score.") {
						need[id] = true
					}
				}
			}
			title, _ := c["deal_title"].(string)
			for _, m := range placeholderRE.FindAllStringSubmatch(title, -1) {
				if !strings.HasPrefix(m[1], "meta.") && !strings.HasPrefix(m[1], "score.") {
					need[m[1]] = true
				}
			}
		}
	}
	out := []string{}
	seen := map[string]bool{}
	for _, f := range pubFields {
		if need[f.ID] && !have[f.ID] && !seen[f.ID] {
			out = append(out, f.Label)
			seen[f.ID] = true
		}
	}
	return out
}

// Create starts preparing a test: version B is a hidden copy of the published version.
func (r *ExperimentRepository) Create(ctx context.Context, formID, companyID string) (*models.Experiment, error) {
	tx, e := r.pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	f, e := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id=$1 AND f.company_id=$2 FOR UPDATE OF f`, formID, companyID))
	if e != nil {
		return nil, e
	}
	if f.VariantOf != nil {
		return nil, ErrVariantForm
	}
	if f.PublishedVersion == nil || f.Status != models.FormPublished {
		return nil, ErrNotPublished
	}
	var exists bool
	if e = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM form_experiments WHERE form_id=$1 AND status<>'ended')`, formID).Scan(&exists); e != nil {
		return nil, e
	}
	if exists {
		return nil, ErrExperimentExists
	}
	var draftID string
	e = tx.QueryRow(ctx, `INSERT INTO forms(owner_id,company_id,title,description,fields,ending,theme,welcome,settings,endings,variant_of) SELECT f.owner_id,f.company_id,v.title,v.description,v.fields,v.ending,v.theme,v.welcome,v.settings,v.endings,f.id FROM forms f JOIN form_versions v ON v.form_id=f.id AND v.version=f.published_version WHERE f.id=$1 RETURNING forms.id::text`, formID).Scan(&draftID)
	if e != nil {
		return nil, e
	}
	x, e := scanExperiment(tx.QueryRow(ctx, `INSERT INTO form_experiments(form_id,draft_form_id,a_version) VALUES($1,$2,$3) RETURNING `+experimentColumns, formID, draftID, *f.PublishedVersion))
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	x.MissingFields = r.missingFields(ctx, formID, draftID)
	return x, nil
}

// Start freezes version B as a version of the form and puts the test on air. split is
// checked by the caller.
func (r *ExperimentRepository) Start(ctx context.Context, formID, companyID string, split int) (*models.Experiment, error) {
	tx, e := r.pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	f, e := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id=$1 AND f.company_id=$2 AND f.variant_of IS NULL FOR UPDATE OF f`, formID, companyID))
	if e != nil {
		return nil, e
	}
	if f.PublishedVersion == nil || f.Status != models.FormPublished {
		return nil, ErrNotPublished
	}
	x, e := scanExperiment(tx.QueryRow(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE form_id=$1 AND status='draft' FOR UPDATE`, formID))
	if e != nil {
		return nil, e
	}
	// Version A is what is published now: the form may have been published again while B
	// was being edited.
	var equal bool
	e = tx.QueryRow(ctx, `SELECT v.title=d.title AND v.description=d.description AND v.fields=d.fields AND v.ending=d.ending AND v.theme=d.theme AND v.welcome=d.welcome AND v.settings=d.settings AND v.endings=d.endings FROM forms f JOIN form_versions v ON v.form_id=f.id AND v.version=$2 JOIN forms d ON d.id=$3 WHERE f.id=$1`, formID, *f.PublishedVersion, *x.DraftFormID).Scan(&equal)
	if e != nil {
		return nil, e
	}
	if equal {
		return nil, ErrNoChanges
	}
	draft, e := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id=$1`, *x.DraftFormID))
	if e != nil {
		return nil, e
	}
	if len(draft.Problems) > 0 {
		return nil, &models.ValidationError{Details: draft.Problems}
	}
	var next int
	if e = tx.QueryRow(ctx, `SELECT coalesce(max(version),0)+1 FROM form_versions WHERE form_id=$1`, formID).Scan(&next); e != nil {
		return nil, e
	}
	_, e = tx.Exec(ctx, `INSERT INTO form_versions(form_id,version,title,description,fields,ending,theme,welcome,settings,endings) SELECT $1,$2,title,description,fields,ending,theme,welcome,settings,endings FROM forms WHERE id=$3`, formID, next, *x.DraftFormID)
	if e != nil {
		return nil, e
	}
	_, e = tx.Exec(ctx, `UPDATE form_experiments SET status='running',a_version=$4,b_version=$2,split=$3,started_at=now(),draft_form_id=NULL WHERE id=$1`, x.ID, next, split, *f.PublishedVersion)
	if e != nil {
		return nil, e
	}
	if _, e = tx.Exec(ctx, `DELETE FROM forms WHERE id=$1`, *x.DraftFormID); e != nil {
		return nil, e
	}
	out, e := scanExperiment(tx.QueryRow(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE id=$1`, x.ID))
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return out, nil
}

// Finish ends the running test; when B wins it becomes the form.
func (r *ExperimentRepository) Finish(ctx context.Context, formID, companyID, winner string) (*models.Experiment, error) {
	tx, e := r.pool.Begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback(ctx)
	if _, e = scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id=$1 AND f.company_id=$2 AND f.variant_of IS NULL FOR UPDATE OF f`, formID, companyID)); e != nil {
		return nil, e
	}
	x, e := scanExperiment(tx.QueryRow(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE form_id=$1 AND status='running' FOR UPDATE`, formID))
	if e != nil {
		return nil, e
	}
	if winner == "b" {
		_, e = tx.Exec(ctx, `UPDATE forms f SET (title,description,fields,ending,theme,welcome,settings,endings)=(v.title,v.description,v.fields,v.ending,v.theme,v.welcome,v.settings,v.endings),published_version=$2,published_at=now(),updated_at=now() FROM form_versions v WHERE f.id=$1 AND v.form_id=f.id AND v.version=$2`, formID, *x.BVersion)
		if e != nil {
			return nil, e
		}
	}
	_, e = tx.Exec(ctx, `UPDATE form_experiments SET status='ended',winner=$2,ended_at=now() WHERE id=$1`, x.ID, winner)
	if e != nil {
		return nil, e
	}
	out, e := scanExperiment(tx.QueryRow(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE id=$1`, x.ID))
	if e != nil {
		return nil, e
	}
	if e = tx.Commit(ctx); e != nil {
		return nil, e
	}
	return out, nil
}

// Discard drops a test that did not start yet, with its version B.
func (r *ExperimentRepository) Discard(ctx context.Context, formID, companyID string) error {
	tx, e := r.pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	if _, e = scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id=$1 AND f.company_id=$2 AND f.variant_of IS NULL FOR UPDATE OF f`, formID, companyID)); e != nil {
		return e
	}
	x, e := scanExperiment(tx.QueryRow(ctx, `SELECT `+experimentColumns+` FROM form_experiments WHERE form_id=$1 AND status='draft' FOR UPDATE`, formID))
	if e != nil {
		return e
	}
	_, e = tx.Exec(ctx, `UPDATE form_experiments SET draft_form_id=NULL WHERE id=$1`, x.ID)
	if e == nil {
		_, e = tx.Exec(ctx, `DELETE FROM forms WHERE id=$1`, *x.DraftFormID)
	}
	if e == nil {
		_, e = tx.Exec(ctx, `DELETE FROM form_experiments WHERE id=$1`, x.ID)
	}
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
