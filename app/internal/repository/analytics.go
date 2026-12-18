package repository

import (
	"context"
	"form/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

// RecordEvent stores an event; a repeat of the same (session, kind, step) is ignored.
func (r *AnalyticsRepository) RecordEvent(ctx context.Context, formID string, e models.FormEvent) error {
	return r.RecordExperimentEvent(ctx, formID, e, "", "")
}

// RecordExperimentEvent is RecordEvent for a visit that may belong to a running A/B test.
// An unknown test or version is left out: it never makes the event fail.
func (r *AnalyticsRepository) RecordExperimentEvent(ctx context.Context, formID string, e models.FormEvent, experiment, variant string) error {
	if variant != models.VariantA && variant != models.VariantB {
		experiment = ""
	}
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO form_events (form_id, session_id, kind, step_key, experiment_id, variant)
		SELECT $1, $2, $3, $4, x.id, CASE WHEN x.id IS NOT NULL THEN $6::text END
		FROM (SELECT 1) one
		LEFT JOIN form_experiments x ON x.form_id = $1 AND x.id::text = $5::text AND x.status = 'running'
		ON CONFLICT (form_id, session_id, kind, step_key) DO NOTHING`,
		formID, e.SessionID, e.Kind, e.StepKey, experiment, variant,
	)
	return mapError(err)
}

// Funnel counts distinct sessions per kind/step and responses in the last `days` days.
func (r *AnalyticsRepository) Funnel(ctx context.Context, formID string, days int) (models.Analytics, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT kind, step_key, COUNT(DISTINCT session_id)
		FROM form_events
		WHERE form_id = $1 AND created_at >= now() - make_interval(days => $2::int)
		GROUP BY kind, step_key`,
		formID, days,
	)
	if err != nil {
		return models.Analytics{}, mapError(err)
	}
	defer rows.Close()

	var list []models.EventRow
	for rows.Next() {
		var x models.EventRow
		if err := rows.Scan(&x.Kind, &x.StepKey, &x.Count); err != nil {
			return models.Analytics{}, err
		}
		list = append(list, x)
	}
	if err := rows.Err(); err != nil {
		return models.Analytics{}, err
	}

	var submits int
	err = r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM responses
		WHERE form_id = $1 AND submitted_at >= now() - make_interval(days => $2::int)`,
		formID, days,
	).Scan(&submits)
	if err != nil {
		return models.Analytics{}, mapError(err)
	}
	return models.BuildAnalytics(list, submits), nil
}
