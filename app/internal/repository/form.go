package repository

import (
	"context"
	"fmt"
	"form/internal/models"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// formSelect reads a form plus whether its working copy differs from the
// latest published version (jsonb <> compares semantically).
const formSelect = `SELECT f.id, f.owner_id, f.company_id, f.title, f.description, f.fields, f.ending,
		f.theme, f.welcome, f.settings, f.endings, f.status,
		f.published_at, f.published_version,
		(v.id IS NOT NULL AND (v.title <> f.title OR v.description <> f.description
			OR v.fields <> f.fields OR v.ending <> f.ending OR v.theme <> f.theme
			OR v.welcome <> f.welcome OR v.settings <> f.settings OR v.endings <> f.endings)),
		f.created_at, f.updated_at, f.variant_of
	FROM forms f
	LEFT JOIN form_versions v ON v.form_id = f.id AND v.version = f.published_version`

const versionColumns = `v.id, v.form_id, v.version, v.title, v.description, v.fields, v.ending,
	v.theme, v.welcome, v.settings, v.endings, v.published_at`

type FormRepository struct {
	pool *pgxpool.Pool
}

func NewFormRepository(pool *pgxpool.Pool) *FormRepository {
	return &FormRepository{pool: pool}
}

func scanForm(row pgx.Row) (*models.Form, error) {
	f := &models.Form{}
	var variantOf pgtype.Text
	err := row.Scan(&f.ID, &f.OwnerID, &f.CompanyID, &f.Title, &f.Description, &f.Fields, &f.Ending,
		&f.Theme, &f.Welcome, &f.Settings, &f.Endings, &f.Status,
		&f.PublishedAt, &f.PublishedVersion, &f.HasUnpublishedChanges, &f.CreatedAt, &f.UpdatedAt, &variantOf)
	if err != nil {
		return nil, mapError(err)
	}
	if variantOf.Valid {
		f.VariantOf = &variantOf.String
	}
	f.CheckProblems()
	return f, nil
}

func scanVersion(row pgx.Row) (*models.FormVersion, error) {
	v := &models.FormVersion{}
	err := row.Scan(&v.ID, &v.FormID, &v.Version, &v.Title, &v.Description, &v.Fields, &v.Ending,
		&v.Theme, &v.Welcome, &v.Settings, &v.Endings, &v.PublishedAt)
	if err != nil {
		return nil, mapError(err)
	}
	return v, nil
}

func (r *FormRepository) Create(ctx context.Context, f *models.Form) error {
	err := r.pool.QueryRow(
		ctx,
		`INSERT INTO forms (owner_id, company_id, title, description, fields, ending, theme, welcome, settings, endings)
		VALUES ($1, $10, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, status, published_at, published_version, created_at, updated_at`,
		f.OwnerID, f.Title, f.Description, f.Fields, f.Ending, f.Theme, f.Welcome, f.Settings, f.Endings, f.CompanyID,
	).Scan(&f.ID, &f.Status, &f.PublishedAt, &f.PublishedVersion, &f.CreatedAt, &f.UpdatedAt)
	return mapError(err)
}

// Get returns the form only if it belongs to companyID; otherwise ErrNotFound.
func (r *FormRepository) Get(ctx context.Context, id, companyID string) (*models.Form, error) {
	return scanForm(r.pool.QueryRow(ctx, formSelect+` WHERE f.id = $1 AND f.company_id = $2`, id, companyID))
}

// ListByCompany lists the team's forms, newest first, with the creator's name.
func (r *FormRepository) ListByCompany(ctx context.Context, companyID string, limit, offset int) ([]models.FormSummary, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT f.id, f.title, f.description, (SELECT count(*) FROM jsonb_array_elements(f.fields) x WHERE x->>'type' NOT IN ('page', 'hidden')), f.status,
			(SELECT count(*) FROM responses WHERE form_id = f.id), coalesce(u.name, ''), f.created_at, f.updated_at
		FROM forms f
		LEFT JOIN users u ON u.id = f.owner_id
		WHERE f.company_id = $1 AND f.variant_of IS NULL
		ORDER BY f.created_at DESC, f.id DESC
		LIMIT $2 OFFSET $3`,
		companyID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	forms := []models.FormSummary{}
	for rows.Next() {
		var f models.FormSummary
		if err := rows.Scan(&f.ID, &f.Title, &f.Description, &f.FieldCount, &f.Status, &f.ResponseCount, &f.CreatedBy, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		forms = append(forms, f)
	}
	return forms, rows.Err()
}

// Update replaces the working copy (everything but status) of an owned form.
// Published versions are never touched, so this is allowed in any status.
func (r *FormRepository) Update(ctx context.Context, f *models.Form) (*models.Form, error) {
	tag, err := r.pool.Exec(
		ctx,
		`UPDATE forms SET title = $3, description = $4, fields = $5, ending = $6,
			theme = $7, welcome = $8, settings = $9, endings = $10, updated_at = now()
		WHERE id = $1 AND company_id = $2`,
		f.ID, f.CompanyID, f.Title, f.Description, f.Fields, f.Ending, f.Theme, f.Welcome, f.Settings, f.Endings,
	)
	if err != nil {
		return nil, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.Get(ctx, f.ID, f.CompanyID)
}

// Publish makes the working copy live. It freezes a new version when the form was
// never published or has unpublished changes; otherwise it only reopens a closed form.
func (r *FormRepository) Publish(ctx context.Context, id, companyID string) (*models.Form, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	// Lock the form row so concurrent publishes cannot pick the same version number.
	f, err := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id = $1 AND f.company_id = $2 FOR UPDATE OF f`, id, companyID))
	if err != nil {
		return nil, err
	}
	if f.VariantOf != nil {
		return nil, ErrVariantForm
	}
	if len(f.Fields) == 0 {
		return nil, ErrFormEmpty
	}
	if len(f.Problems) > 0 {
		return nil, &models.ValidationError{Details: f.Problems}
	}

	needsVersion := f.PublishedVersion == nil || f.HasUnpublishedChanges
	if !needsVersion && f.Status == models.FormPublished {
		return nil, ErrNothingToPublish
	}

	if needsVersion {
		var next int
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(version), 0) + 1 FROM form_versions WHERE form_id = $1`, id).Scan(&next); err != nil {
			return nil, err
		}
		var running bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM form_experiments WHERE form_id=$1 AND status='running')`, id).Scan(&running); err != nil {
			return nil, err
		}
		if running {
			return nil, ErrExperimentRunning
		}
		if _, err := tx.Exec(
			ctx,
			`INSERT INTO form_versions (form_id, version, title, description, fields, ending, theme, welcome, settings, endings)
			SELECT id, $2, title, description, fields, ending, theme, welcome, settings, endings FROM forms WHERE id = $1`,
			id, next,
		); err != nil {
			return nil, fmt.Errorf("insert version: %w", err)
		}
		if _, err := tx.Exec(
			ctx,
			`UPDATE forms SET status = 'published', published_version = $2, published_at = now(), updated_at = now()
			WHERE id = $1`,
			id, next,
		); err != nil {
			return nil, fmt.Errorf("publish: %w", err)
		}
	} else if _, err := tx.Exec(ctx, `UPDATE forms SET status = 'published', updated_at = now() WHERE id = $1`, id); err != nil {
		return nil, fmt.Errorf("reopen: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.Get(ctx, id, companyID)
}

// Close stops a published form from accepting responses.
func (r *FormRepository) Close(ctx context.Context, id, companyID string) (*models.Form, error) {
	f, err := r.Get(ctx, id, companyID)
	if err != nil {
		return nil, err
	}
	if f.VariantOf != nil {
		return nil, ErrVariantForm
	}
	tag, err := r.pool.Exec(
		ctx,
		`UPDATE forms SET status = 'closed', updated_at = now()
		WHERE id = $1 AND company_id = $2 AND status = 'published'`,
		id, companyID,
	)
	if err != nil {
		return nil, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		if _, err := r.Get(ctx, id, companyID); err != nil {
			return nil, err
		}
		return nil, ErrInvalidState
	}
	return r.Get(ctx, id, companyID)
}

// GetLiveVersion returns a version of a published form for respondents.
// version 0 means the latest published version. ErrNotFound unless the form is
// published and the version exists.
func (r *FormRepository) GetLiveVersion(ctx context.Context, formID string, version int) (*models.FormVersion, error) {
	return scanVersion(r.pool.QueryRow(
		ctx,
		`SELECT `+versionColumns+`
		FROM forms f
		JOIN form_versions v ON v.form_id = f.id AND v.version = COALESCE(NULLIF($2::int, 0), f.published_version)
		WHERE f.id = $1 AND f.status = 'published'`,
		formID, version,
	))
}

// GetPublicVersion selects a version for a respondent and returns test metadata.
func (r *FormRepository) GetPublicVersion(ctx context.Context, formID, ab string, draw func(int) int) (*models.FormVersion, *models.PublicExperiment, error) {
	var id, variant string
	var bversion, split int
	err := r.pool.QueryRow(ctx, `SELECT e.id::text,e.b_version,e.split FROM form_experiments e JOIN forms f ON f.id=e.form_id WHERE f.id=$1 AND f.status='published' AND e.status='running'`, formID).Scan(&id, &bversion, &split)
	if err != nil {
		v, fallbackErr := r.GetLiveVersion(ctx, formID, 0)
		return v, nil, fallbackErr
	}
	variant = ChooseExperimentVariant(ab, id, split, draw)
	version := 0
	if variant == models.VariantB {
		version = bversion
	}
	v, e := r.GetLiveVersion(ctx, formID, version)
	if e != nil {
		return nil, nil, e
	}
	return v, &models.PublicExperiment{ID: id, Variant: variant}, nil
}

// ChooseExperimentVariant honors a sticky assignment or draws B by split percent.
func ChooseExperimentVariant(ab, id string, split int, draw func(int) int) string {
	if ab == id+".b" {
		return models.VariantB
	}
	if ab == id+".a" {
		return models.VariantA
	}
	if draw == nil {
		draw = rand.Intn
	}
	if draw(100) < split {
		return models.VariantB
	}
	return models.VariantA
}

// GetSubmissionVersion accepts a submitted B snapshot only during its test.
func (r *FormRepository) GetSubmissionVersion(ctx context.Context, formID string, version int, experimentID string) (*models.FormVersion, *string, error) {
	if experimentID == "" {
		v, e := r.GetLiveVersion(ctx, formID, 0)
		return v, nil, e
	}
	var variant string
	var selected int
	err := r.pool.QueryRow(ctx, `SELECT v.version,CASE WHEN v.version=e.b_version THEN 'b' ELSE 'a' END FROM forms f JOIN form_experiments e ON e.form_id=f.id AND e.status='running' AND e.id=$3 JOIN form_versions v ON v.form_id=f.id AND v.version=COALESCE(NULLIF($2,0),f.published_version) WHERE f.id=$1 AND f.status='published' AND v.version IN (f.published_version,e.b_version)`, formID, version, experimentID).Scan(&selected, &variant)
	if err != nil { // The public submit path treats stale or unknown experiments as the published form.
		v, e := r.GetLiveVersion(ctx, formID, 0)
		return v, nil, e
	}
	v, e := r.GetLiveVersion(ctx, formID, selected)
	return v, &variant, e
}

// ListVersions returns every published version of a form, newest first, with response counts.
func (r *FormRepository) ListVersions(ctx context.Context, formID string) ([]models.FormVersion, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT `+versionColumns+`, (SELECT count(*) FROM responses WHERE version_id = v.id), EXISTS(SELECT 1 FROM form_experiments e WHERE e.form_id=v.form_id AND e.b_version=v.version)
		FROM form_versions v
		WHERE v.form_id = $1
		ORDER BY v.version DESC`,
		formID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.FormVersion{}
	for rows.Next() {
		var v models.FormVersion
		if err := rows.Scan(&v.ID, &v.FormID, &v.Version, &v.Title, &v.Description, &v.Fields, &v.Ending,
			&v.Theme, &v.Welcome, &v.Settings, &v.Endings, &v.PublishedAt, &v.ResponseCount, &v.VariantB); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *FormRepository) Delete(ctx context.Context, id, companyID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM forms WHERE id = $1 AND company_id = $2`, id, companyID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Duplicate copies the working copy of a company form into a new draft of the same
// company created by userID, in one transaction. Responses, versions, events and
// integrations are not copied; the meeting booking setup is.
func (r *FormRepository) Duplicate(ctx context.Context, id, companyID, userID string) (*models.Form, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	src, err := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id = $1 AND f.company_id = $2 FOR SHARE OF f`, id, companyID))
	if err != nil {
		return nil, err
	}
	if src.VariantOf != nil {
		return nil, ErrVariantForm
	}
	cp := &models.Form{
		OwnerID: &userID, CompanyID: companyID, Title: models.DuplicateTitle(src.Title), Description: src.Description,
		Fields: src.Fields, Ending: src.Ending, Theme: src.Theme, Welcome: src.Welcome,
		Settings: src.Settings, Endings: src.Endings,
	}
	err = tx.QueryRow(
		ctx,
		`INSERT INTO forms (owner_id, company_id, title, description, fields, ending, theme, welcome, settings, endings)
		VALUES ($1, $10, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		cp.OwnerID, cp.Title, cp.Description, cp.Fields, cp.Ending, cp.Theme, cp.Welcome, cp.Settings, cp.Endings, cp.CompanyID,
	).Scan(&cp.ID)
	if err != nil {
		return nil, mapError(err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO form_booking (form_id, config) SELECT $1, config FROM form_booking WHERE form_id = $2`, cp.ID, id); err != nil {
		return nil, mapError(err)
	}
	out, err := scanForm(tx.QueryRow(ctx, formSelect+` WHERE f.id = $1`, cp.ID))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// MetaPixel returns the Pixel ID and event name of the form's active Meta Ads
// integration, or "" and "". Errors also return "": a missing Pixel must never break
// the public form.
func (r *FormRepository) MetaPixel(ctx context.Context, formID string) (pixelID, eventName string) {
	_ = r.pool.QueryRow(ctx, `SELECT coalesce(config->>'pixel_id',''),coalesce(nullif(config->>'event_name',''),'Lead')
		FROM form_integrations WHERE form_id=$1 AND kind='meta' AND enabled ORDER BY created_at LIMIT 1`, formID).Scan(&pixelID, &eventName)
	if pixelID == "" {
		return "", ""
	}
	return pixelID, eventName
}
