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
func ValidateEndingVariants(variants []EndingVariant, fields []Field) []string {
	var problems []string
	allowed := make(map[string]*Field, len(fields))
	for i := range fields {
		if fields[i].Type != FieldPage {
			allowed[fields[i].ID] = &fields[i]
		}
	}
	for i, variant := range variants {
		prefix := fmt.Sprintf("endings[%d]", i)
		if variant.Condition == nil {
			problems = append(problems, prefix+".condition.rules: at least one rule is required")
		} else {
			validateCondition(variant.Condition, allowed, prefix+".condition", func(path, format string, args ...any) {
				problems = append(problems, path+": "+fmt.Sprintf(format, args...))
			})
		}
		for _, problem := range ValidateEnding(variant.Ending) {
			problems = append(problems, prefix+"."+strings.TrimPrefix(problem, "ending."))
		}
	}
	return problems
}
