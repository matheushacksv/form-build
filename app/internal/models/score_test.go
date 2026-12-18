package models

import "testing"

func TestComputeScore(t *testing.T) {
	fields := []Field{
		{ID: "one", Type: FieldSingleChoice, Options: []Option{{Value: "a", Points: 80}, {Value: "b", Points: -20}}},
		{ID: "many", Type: FieldMultipleChoice, Options: []Option{{Value: "x", Points: 10}, {Value: "y", Points: 30}}},
		{ID: "hidden", Type: FieldSingleChoice, Options: []Option{{Value: "yes", Points: 100}}},
	}
	tests := []struct {
		name    string
		scoring *Scoring
		answers map[string]any
		want    *Score
	}{
		{"single", &Scoring{Warm: 20, Hot: 80}, map[string]any{"one": "a"}, &Score{Points: 80, Level: ScoreHot}},
		{"multiple", &Scoring{Warm: 20, Hot: 80}, map[string]any{"many": []any{"x", "y"}}, &Score{Points: 40, Level: ScoreWarm}},
		{"hidden question absent", &Scoring{Warm: 20, Hot: 80}, map[string]any{}, &Score{Points: 0, Level: ScoreCold}},
		{"negative", &Scoring{Warm: -10, Hot: 50}, map[string]any{"one": "b"}, &Score{Points: -20, Level: ScoreCold}},
		{"limits", &Scoring{Warm: -100000, Hot: 100000}, map[string]any{"many": []string{"x", "y"}}, &Score{Points: 40, Level: ScoreWarm}},
		{"off", nil, map[string]any{}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeScore(tt.scoring, fields, tt.answers)
			if tt.want == nil {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil || *got != *tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
