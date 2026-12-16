package models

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
// TODO(worker D): implement.
func ValidateEndingVariants(variants []EndingVariant, fields []Field) []string { return nil }
