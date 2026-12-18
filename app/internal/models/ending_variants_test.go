package models

import (
	"strings"
	"testing"
)

func TestValidateEndingVariants(t *testing.T) {
	fields := []Field{
		{ID: "first", Type: FieldShortText, Label: "First"},
		{ID: "page", Type: FieldPage, Label: "Page"},
		{ID: "choice", Type: FieldSingleChoice, Label: "Choice", Options: []Option{{Value: "yes", Label: "Yes"}}},
	}
	cond := func(rule Rule) *Condition { return &Condition{Logic: LogicAll, Rules: []Rule{rule}} }
	tests := []struct {
		name    string
		variant EndingVariant
		want    string
	}{
		{"nil condition", EndingVariant{}, "endings[0].condition.rules"},
		{"empty rules", EndingVariant{Condition: &Condition{Logic: LogicAll}}, "endings[0].condition.rules"},
		{"page target", EndingVariant{Condition: cond(Rule{Field: "page", Operator: OpIsEmpty})}, "endings[0].condition.rules[0].field"},
		{"unknown target", EndingVariant{Condition: cond(Rule{Field: "missing", Operator: OpIsEmpty})}, "endings[0].condition.rules[0].field"},
		{"wrong operator", EndingVariant{Condition: cond(Rule{Field: "choice", Operator: OpContains, Value: "yes"})}, "endings[0].condition.rules[0].operator"},
		{"valid later target", EndingVariant{Condition: cond(Rule{Field: "choice", Operator: OpEquals, Value: "yes"})}, ""},
		{"ending prefix", EndingVariant{Condition: cond(Rule{Field: "first", Operator: OpIsEmpty}), Ending: Ending{Type: EndingRedirect, RedirectURL: "/bad"}}, "endings[0].ending.redirect_url"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateEndingVariants([]EndingVariant{tt.variant}, fields, Settings{})
			if tt.want == "" && len(got) != 0 {
				t.Fatalf("unexpected problems: %v", got)
			}
			if tt.want != "" {
				found := false
				for _, p := range got {
					if strings.HasPrefix(p, tt.want+":") {
						found = true
					}
				}
				if !found {
					t.Fatalf("problems %v do not include %q", got, tt.want)
				}
			}
		})
	}
}

func TestValidateEndingVariantScoreField(t *testing.T) {
	variant := EndingVariant{Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: ScoreField, Operator: OpEquals, Value: "hot"}}}}
	if got := ValidateEndingVariants([]EndingVariant{variant}, nil, Settings{}); len(got) != 1 || got[0] != "endings[0].condition.rules[0].field: lead scoring is off" {
		t.Fatalf("scoring off: %v", got)
	}
	settings := Settings{Scoring: &Scoring{Warm: 20, Hot: 80}}
	if got := ValidateEndingVariants([]EndingVariant{variant}, nil, settings); len(got) != 0 {
		t.Fatalf("scoring on: %v", got)
	}
}
