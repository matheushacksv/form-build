package integrations

import (
	"context"
	"errors"
	"time"
)

// deliveryIDKey carries the delivery being processed down to deliverPipedrive.
type deliveryIDKey struct{}

// saveCreated stores the deal and person of this delivery so a meeting can be attached
// to them. Best effort: a failure only means the meeting waits and retries.
func (s *Service) saveCreated(ctx context.Context, dealID, personID any) {
	id, _ := ctx.Value(deliveryIDKey{}).(string)
	deal, okDeal := pipedriveID(dealID)
	person, okPerson := pipedriveID(personID)
	if id == "" || s.Pool == nil || !okDeal || !okPerson {
		return
	}
	_, _ = s.Pool.Exec(ctx, `UPDATE integration_deliveries SET pipedrive_deal_id=$2,pipedrive_person_id=$3 WHERE id=$1`, id, deal, person)
}

// Call sends one request to Pipedrive with a company token. path is relative to API v2;
// "../v1/..." reaches v1. A non-2xx answer is an error; see IsPermanent.
func (s *Service) Call(ctx context.Context, token, method, path string, body any) (map[string]any, error) {
	_, res, err := s.pipedrive(ctx, token, method, path, body)
	return res, err
}

// IsPermanent tells whether retrying the same Pipedrive request is pointless.
func IsPermanent(err error) bool {
	var p interface{ Permanent() bool }
	return errors.As(err, &p) && p.Permanent()
}

// RetryDelay is how long to wait after the given failed attempt (1 based).
func RetryDelay(attempt int) time.Duration { return retryDelay(attempt) }

// MappedFields maps each target of a Pipedrive config ("person.email") to its form field id.
func MappedFields(cfg map[string]any) map[string]string {
	out := map[string]string{}
	for _, m := range configMappings(cfg) {
		if _, dup := out[m.Target]; !dup {
			out[m.Target] = m.FieldID
		}
	}
	return out
}

// DealLabels lists the options of the Pipedrive deal label field.
func (s *Service) DealLabels(ctx context.Context, token string) ([]PipedriveOption, error) {
	fields, err := s.fieldsOf(ctx, token, "deal")
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if f.Key == "label" || f.Key == "label_ids" {
			return f.Options, nil
		}
	}
	return []PipedriveOption{}, nil
}
