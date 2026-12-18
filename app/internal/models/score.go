package models

// ScoreLevel is the temperature of a lead.
type ScoreLevel string

const (
	ScoreCold ScoreLevel = "cold"
	ScoreWarm ScoreLevel = "warm"
	ScoreHot  ScoreLevel = "hot"
)

// ScoreField is a pseudo question that conditions of ending screens may use: it
// behaves like a single choice whose answer is the ScoreLevel. Real field ids start
// with a letter, so it never clashes.
const ScoreField = "_score"

// Scoring turns lead scoring on. A total >= Hot is hot, >= Warm is warm, else cold.
type Scoring struct {
	Warm int `json:"warm"`
	Hot  int `json:"hot"`
}

// Score is the result for one response.
type Score struct {
	Points int        `json:"points"`
	Level  ScoreLevel `json:"level"`
}

// ComputeScore adds the points of the options picked in cleaned answers (the output of
// ValidateAnswers, so hidden questions do not count). nil when the form has no scoring.
// Keep in sync with computeScore in web/src/lib/score.ts.
func ComputeScore(s *Scoring, fields []Field, answers map[string]any) *Score {
	if s == nil {
		return nil
	}
	picked := func(answer any, value string) bool {
		switch a := answer.(type) {
		case string:
			return a == value
		case []string:
			for _, v := range a {
				if v == value {
					return true
				}
			}
		case []any:
			for _, v := range a {
				if v == value {
					return true
				}
			}
		}
		return false
	}
	out := &Score{Level: ScoreCold}
	for _, f := range fields {
		if f.Type != FieldSingleChoice && f.Type != FieldMultipleChoice {
			continue
		}
		for _, o := range f.Options {
			if picked(answers[f.ID], o.Value) {
				out.Points += o.Points
			}
		}
	}
	if out.Points >= s.Hot {
		out.Level = ScoreHot
	} else if out.Points >= s.Warm {
		out.Level = ScoreWarm
	}
	return out
}
