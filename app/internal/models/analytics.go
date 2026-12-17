package models

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	EventView  = "view"
	EventStart = "start"
	EventStep  = "step"

	MaxStepKeyLen = 100
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// FormEvent is one anonymous funnel event of a respondent session.
type FormEvent struct {
	SessionID string `json:"session_id"`
	Kind      string `json:"kind"`
	StepKey   string `json:"step_key"`
}

// Validate checks the event and normalises StepKey: only 'step' events carry one.
func (e *FormEvent) Validate() error {
	if !uuidPattern.MatchString(e.SessionID) {
		return errors.New("session_id must be a uuid")
	}
	e.SessionID = strings.ToLower(e.SessionID)
	switch e.Kind {
	case EventView, EventStart:
		e.StepKey = ""
	case EventStep:
		if utf8.RuneCountInString(e.StepKey) > MaxStepKeyLen {
			return errors.New("step_key must have at most 100 characters")
		}
		if strings.ContainsRune(e.StepKey, 0) || !utf8.ValidString(e.StepKey) {
			return errors.New("step_key is invalid")
		}
	default:
		return errors.New("kind must be view, start or step")
	}
	return nil
}

// StepReach is how many distinct sessions saw one step.
type StepReach struct {
	Key     string `json:"key"`
	Reached int    `json:"reached"`
}

// Analytics is the funnel of a form in a period. Step labels and order are
// resolved by the client from the loaded form.
type Analytics struct {
	Views   int         `json:"views"`
	Starts  int         `json:"starts"`
	Submits int         `json:"submits"`
	Steps   []StepReach `json:"steps"`
}

// AnalyticsDays validates ?days=: 7, 30 or 90 (default 30).
func AnalyticsDays(raw string) (int, bool) {
	switch raw {
	case "":
		return 30, true
	case "7":
		return 7, true
	case "30":
		return 30, true
	case "90":
		return 90, true
	}
	return 0, false
}

// EventRow is one grouped count from the database.
type EventRow struct {
	Kind    string
	StepKey string
	Count   int
}

// BuildAnalytics folds grouped event counts into the funnel payload.
// Steps are sorted by key for a stable payload.
func BuildAnalytics(rows []EventRow, submits int) Analytics {
	a := Analytics{Submits: submits, Steps: []StepReach{}}
	for _, r := range rows {
		switch r.Kind {
		case EventView:
			a.Views = r.Count
		case EventStart:
			a.Starts = r.Count
		case EventStep:
			a.Steps = append(a.Steps, StepReach{Key: r.StepKey, Reached: r.Count})
		}
	}
	sortSteps(a.Steps)
	return a
}

func sortSteps(s []StepReach) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j].Key < s[j-1].Key; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
