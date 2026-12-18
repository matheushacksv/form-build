package models

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	MaxFields         = 200
	MaxOptions        = 100
	MaxConditionRules = 20
)

var (
	fieldIDPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	countryCodePattern = regexp.MustCompile(`^[A-Z]{2}$`)
)

// operatorsByType lists which condition operators each field type supports.
var operatorsByType = map[FieldType][]Operator{
	FieldShortText:      {OpEquals, OpNotEquals, OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
	FieldLongText:       {OpEquals, OpNotEquals, OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
	FieldEmail:          {OpEquals, OpNotEquals, OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
	FieldPhone:          {OpEquals, OpNotEquals, OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
	FieldNumber:         {OpEquals, OpNotEquals, OpGreaterThan, OpLessThan, OpIsEmpty, OpIsNotEmpty},
	FieldDate:           {OpEquals, OpNotEquals, OpGreaterThan, OpLessThan, OpIsEmpty, OpIsNotEmpty},
	FieldSingleChoice:   {OpEquals, OpNotEquals, OpIsEmpty, OpIsNotEmpty},
	FieldMultipleChoice: {OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
	FieldCheckbox:       {OpEquals, OpNotEquals},
	FieldHidden:         {OpEquals, OpNotEquals, OpContains, OpNotContains, OpIsEmpty, OpIsNotEmpty},
}

// ValidateForm checks everything a form needs before it can be published.
// Drafts may be saved with problems; publishing requires an empty result.
func ValidateForm(title string, fields []Field) []string {
	var errs []string
	if strings.TrimSpace(title) == "" {
		errs = append(errs, "title: is required")
	}
	return append(errs, ValidateFields(fields)...)
}

// ValidationError carries the ValidateForm problems that blocked an operation.
type ValidationError struct {
	Details []string
}

func (e *ValidationError) Error() string {
	return "invalid form: " + strings.Join(e.Details, "; ")
}

// ValidateFields checks a form definition and returns every problem found,
// each prefixed with its JSON path. An empty result means the fields are valid.
func ValidateFields(fields []Field) []string {
	var errs []string
	add := func(path, format string, args ...any) {
		errs = append(errs, path+": "+fmt.Sprintf(format, args...))
	}

	if len(fields) > MaxFields {
		add("fields", "at most %d fields allowed", MaxFields)
		return errs
	}

	// Fields seen so far; conditions may only reference earlier fields,
	// which keeps the form order meaningful and rules out cycles.
	earlier := map[string]*Field{}

	for i := range fields {
		f := &fields[i]
		p := fmt.Sprintf("fields[%d]", i)

		switch {
		case !fieldIDPattern.MatchString(f.ID):
			add(p+".id", "must match %s", fieldIDPattern)
		case earlier[f.ID] != nil:
			add(p+".id", "duplicate id %q", f.ID)
		}

		if f.Type == FieldPage {
			validatePage(fields, i, p, add)
			validateEffect(f.Effect, p+".effect", add)
		} else if f.Type == FieldBlock {
			if f.Label != "" || f.Description != "" || f.Placeholder != "" || f.Required || len(f.Options) > 0 || f.MinLength != nil || f.MaxLength != nil || f.Min != nil || f.Max != nil || f.Display != "" || f.Step != nil || f.Prefix != "" || f.Suffix != "" || f.DefaultCountry != "" || f.Effect != nil {
				add(p, "a block only accepts id, content and condition")
			}
			if f.Block == nil {
				add(p+".block", "is required")
			} else {
				validateBlock(f.Block, p+".block", earlier, add)
			}
		} else {
			if f.Effect != nil {
				add(p+".effect", "only allowed for page")
				validateEffect(f.Effect, p+".effect", add)
			}
			if _, ok := operatorsByType[f.Type]; !ok {
				add(p+".type", "unknown type %q", f.Type)
			}
			if f.Label == "" {
				add(p+".label", "is required")
			}
			validateOptions(f, p, add)
			validateLimits(f, p, add)
			validateNumberDisplay(f, p, add)
			if f.Block != nil {
				add(p+".block", "only allowed for block")
			}
			if f.Type == FieldHidden {
				validateHidden(f, p, add)
			}
			if f.DefaultCountry != "" {
				if f.Type != FieldPhone {
					add(p+".default_country", "only allowed for phone")
				} else if !countryCodePattern.MatchString(f.DefaultCountry) {
					add(p+".default_country", "must be a 2-letter country code")
				}
			}
		}

		if f.Condition != nil {
			validateCondition(f.Condition, earlier, p+".condition", add)
		}

		if f.ID != "" && earlier[f.ID] == nil {
			earlier[f.ID] = f
		}
	}
	return errs
}

// validatePage checks a page marker: it holds only presentation settings and
// must be followed by at least one question before the next page or the end.
func validatePage(fields []Field, i int, p string, add func(string, string, ...any)) {
	f := &fields[i]
	if f.Required || len(f.Options) > 0 || f.Placeholder != "" || f.DefaultCountry != "" ||
		f.MinLength != nil || f.MaxLength != nil || f.Min != nil || f.Max != nil || f.Display != "" || f.Step != nil || f.Prefix != "" || f.Suffix != "" || f.Block != nil {
		add(p, "a page only accepts label, description and condition")
	}
	if i+1 == len(fields) || fields[i+1].Type == FieldPage {
		add(p, "page has no questions")
	}
}

func validateNumberDisplay(f *Field, p string, add func(string, string, ...any)) {
	if f.Display == "" {
		if f.Step != nil || f.Prefix != "" || f.Suffix != "" {
			add(p+".display", "only allowed for slider")
		}
		return
	}
	if f.Type != FieldNumber {
		add(p+".display", "only allowed for number")
		return
	}
	switch f.Display {
	case "stars", "nps", "faces", "slider":
	default:
		add(p+".display", "unknown display %q", f.Display)
		return
	}
	if f.Min == nil || f.Max == nil {
		add(p+".display", "needs min and max")
		return
	}
	if *f.Min >= *f.Max {
		add(p+".display", "min must be less than max")
	}
	switch f.Display {
	case "stars":
		if *f.Min != 1 || *f.Max < 3 || *f.Max > 10 {
			add(p+".display", "must be between min 1 and max 3..10")
		}
	case "nps":
		if *f.Min != 0 || *f.Max != 10 {
			add(p+".display", "must be between min 0 and max 10")
		}
	case "faces":
		if *f.Min != 1 || *f.Max != 5 {
			add(p+".display", "must be between min 1 and max 5")
		}
	case "slider":
		if f.Step != nil && *f.Step <= 0 {
			add(p+".step", "must be > 0")
		}
		if f.Step != nil && *f.Step > 0 && (*f.Max-*f.Min) / *f.Step > 1000 {
			add(p+".step", "at most 1000 steps allowed")
		}
	}
	if f.Display != "slider" && (f.Step != nil || f.Prefix != "" || f.Suffix != "") {
		add(p+".display", "step, prefix and suffix only allowed for slider")
	}
	if len([]rune(f.Prefix)) > 12 {
		add(p+".prefix", "must be at most 12 characters")
	}
	if len([]rune(f.Suffix)) > 12 {
		add(p+".suffix", "must be at most 12 characters")
	}
}

// validateHidden checks a hidden field: only id and label (the label names the
// response column) and optionally nothing else.
func validateHidden(f *Field, p string, add func(string, string, ...any)) {
	if f.Required || f.Placeholder != "" || f.DefaultCountry != "" || f.Condition != nil {
		add(p, "a hidden field only accepts id and label")
	}
}

func isChoice(t FieldType) bool {
	return t == FieldSingleChoice || t == FieldMultipleChoice
}

func isText(t FieldType) bool {
	return t == FieldShortText || t == FieldLongText || t == FieldEmail
}

func validateOptions(f *Field, p string, add func(string, string, ...any)) {
	if !isChoice(f.Type) {
		if len(f.Options) > 0 {
			add(p+".options", "only allowed for single_choice and multiple_choice")
		}
		return
	}
	if len(f.Options) == 0 {
		add(p+".options", "at least one option is required")
		return
	}
	if len(f.Options) > MaxOptions {
		add(p+".options", "at most %d options allowed", MaxOptions)
		return
	}
	seen := map[string]bool{}
	for j, o := range f.Options {
		op := fmt.Sprintf("%s.options[%d]", p, j)
		if o.Points < -1000 || o.Points > 1000 {
			add(op+".points", "must be between -1000 and 1000")
		}
		if o.Value == "" {
			add(op+".value", "is required")
		} else if seen[o.Value] {
			add(op+".value", "duplicate value %q", o.Value)
		}
		seen[o.Value] = true
		if o.Label == "" {
			add(op+".label", "is required")
		}
		if len([]rune(o.Icon)) > 16 {
			add(op+".icon", "must be at most 16 characters")
		}
		validateEffect(o.Effect, op+".effect", add)
		if o.Reaction != "" {
			if f.Type != FieldSingleChoice {
				add(op+".reaction", "only allowed for single_choice")
			}
			if len([]rune(o.Reaction)) > 80 {
				add(op+".reaction", "must be at most 80 characters")
			}
		}
		for _, problem := range validateImageURL(o.ImageURL) {
			add(op+".image_url", "%s", problem)
		}
	}
}

func validateLimits(f *Field, p string, add func(string, string, ...any)) {
	if f.MinLength != nil || f.MaxLength != nil {
		if !isText(f.Type) {
			add(p, "min_length/max_length only allowed for text and email fields")
		} else {
			if f.MinLength != nil && *f.MinLength < 0 {
				add(p+".min_length", "must be >= 0")
			}
			if f.MaxLength != nil && *f.MaxLength < 1 {
				add(p+".max_length", "must be >= 1")
			}
			if f.MinLength != nil && f.MaxLength != nil && *f.MinLength > *f.MaxLength {
				add(p, "min_length must be <= max_length")
			}
		}
	}
	if f.Min != nil || f.Max != nil {
		if f.Type != FieldNumber {
			add(p, "min/max only allowed for number fields")
		} else if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			add(p, "min must be <= max")
		}
	}
}

func validateCondition(c *Condition, earlier map[string]*Field, p string, add func(string, string, ...any)) {
	if c.Logic != LogicAll && c.Logic != LogicAny {
		add(p+".logic", `must be "all" or "any"`)
	}
	if len(c.Rules) == 0 {
		add(p+".rules", "at least one rule is required")
		return
	}
	if len(c.Rules) > MaxConditionRules {
		add(p+".rules", "at most %d rules allowed", MaxConditionRules)
		return
	}

	for k, r := range c.Rules {
		rp := fmt.Sprintf("%s.rules[%d]", p, k)

		target := earlier[r.Field]
		if target == nil {
			add(rp+".field", "%q must be the id of a field defined before this one", r.Field)
			continue
		}
		if target.Type == FieldPage {
			add(rp+".field", "%q is a page, not a question", r.Field)
			continue
		}
		if target.Type == FieldBlock {
			add(rp+".field", "%q is a block, not a question", r.Field)
			continue
		}
		if !slices.Contains(operatorsByType[target.Type], r.Operator) {
			add(rp+".operator", "%q not supported for %s field %q", r.Operator, target.Type, target.ID)
			continue
		}

		if r.Operator == OpIsEmpty || r.Operator == OpIsNotEmpty {
			if r.Value != nil {
				add(rp+".value", "must be omitted for %s", r.Operator)
			}
			continue
		}
		if msg := checkRuleValue(target, r.Value); msg != "" {
			add(rp+".value", "%s", msg)
		}
	}
}

// checkRuleValue verifies that a rule value matches the referenced field's type.
func checkRuleValue(target *Field, v any) string {
	switch target.Type {
	case FieldShortText, FieldLongText, FieldEmail, FieldPhone, FieldHidden:
		if s, ok := v.(string); !ok || s == "" {
			return "must be a non-empty string"
		}
	case FieldNumber:
		if _, ok := v.(float64); !ok {
			return "must be a number"
		}
	case FieldDate:
		s, ok := v.(string)
		if !ok {
			return "must be a date string YYYY-MM-DD"
		}
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return "must be a date string YYYY-MM-DD"
		}
	case FieldCheckbox:
		if _, ok := v.(bool); !ok {
			return "must be true or false"
		}
	case FieldSingleChoice, FieldMultipleChoice:
		s, ok := v.(string)
		if !ok || !slices.ContainsFunc(target.Options, func(o Option) bool { return o.Value == s }) {
			return fmt.Sprintf("must be one of the option values of field %q", target.ID)
		}
	}
	return ""
}
