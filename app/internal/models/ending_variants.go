package models

import (
	"fmt"
	"strings"
)

// MaxEndingVariants caps conditional endings per form.
const MaxEndingVariants = 20

// EndingVariant is a confirmation screen shown when its condition matches the
// answers. Variants are checked in order; the first match wins, otherwise the
// form's default Ending is used.
type EndingVariant struct {
	Condition *Condition `json:"condition"`
	Ending    Ending     `json:"ending"`
}

// ValidateEndingVariants returns problems as "endings[i].<path>: <message>".
func ValidateEndingVariants(variants []EndingVariant, fields []Field, settings Settings) []string {
	var problems []string
	allowed := make(map[string]*Field, len(fields))
	for i := range fields {
		allowed[fields[i].ID] = &fields[i]
	}
	if settings.Scoring != nil {
		allowed[ScoreField] = &Field{ID: ScoreField, Type: FieldSingleChoice, Options: []Option{{Value: string(ScoreHot)}, {Value: string(ScoreWarm)}, {Value: string(ScoreCold)}}}
	}
	for i, variant := range variants {
		prefix := fmt.Sprintf("endings[%d]", i)
		if variant.Condition == nil {
			problems = append(problems, prefix+".condition.rules: at least one rule is required")
		} else {
			validateCondition(variant.Condition, allowed, prefix+".condition", func(path, format string, args ...any) {
				for k, rule := range variant.Condition.Rules {
					if rule.Field == ScoreField && settings.Scoring == nil && path == fmt.Sprintf("%s.condition.rules[%d].field", prefix, k) {
						problems = append(problems, fmt.Sprintf("%s.condition.rules[%d].field: lead scoring is off", prefix, k))
						return
					}
				}
				problems = append(problems, path+": "+fmt.Sprintf(format, args...))
			})
		}
		for _, problem := range ValidateEnding(variant.Ending, settings.Scoring) {
			problems = append(problems, prefix+".ending."+strings.TrimPrefix(problem, "ending."))
		}
	}
	return problems
}
