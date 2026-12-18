package models

import (
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// EvaluateCondition reports whether a field with this condition is visible.
// nil condition -> true. answers holds already-cleaned answers keyed by field id.
func EvaluateCondition(c *Condition, answers map[string]any) bool {
	if c == nil {
		return true
	}
	if c.Logic == LogicAll {
		for _, r := range c.Rules {
			if !evaluateRule(r, answers) {
				return false
			}
		}
		return true
	}
	if c.Logic == LogicAny {
		for _, r := range c.Rules {
			if evaluateRule(r, answers) {
				return true
			}
		}
	}
	return false
}

func evaluateRule(r Rule, answers map[string]any) bool {
	a, exists := answers[r.Field]
	if !exists || a == nil {
		if _, isBool := r.Value.(bool); isBool {
			a = false
			exists = true
		}
	}
	empty := !exists || answerEmpty(a)
	switch r.Operator {
	case OpIsEmpty:
		return empty
	case OpIsNotEmpty:
		return !empty
	}

	if r.Operator == OpEquals || r.Operator == OpNotEquals {
		var equal bool
		switch v := a.(type) {
		case string:
			want, ok := r.Value.(string)
			equal = ok && v == want
		case float64:
			want, ok := r.Value.(float64)
			equal = ok && v == want
		case bool:
			want, ok := r.Value.(bool)
			equal = ok && v == want
		default:
			if r.Operator == OpNotEquals && empty {
				return true
			}
			return false
		}
		if r.Operator == OpNotEquals {
			return !equal
		}
		return equal
	}

	switch r.Operator {
	case OpContains, OpNotContains:
		if empty && r.Operator == OpNotContains {
			return true
		}
		matched := false
		switch v := a.(type) {
		case string:
			want, ok := r.Value.(string)
			matched = ok && strings.Contains(strings.ToLower(v), strings.ToLower(want))
		case []any:
			want, ok := r.Value.(string)
			if ok {
				for _, item := range v {
					s, valid := item.(string)
					if !valid {
						return false
					}
					if s == want {
						matched = true
					}
				}
			}
		default:
			return false
		}
		if r.Operator == OpNotContains {
			return !matched
		}
		return matched
	case OpGreaterThan, OpLessThan:
		if empty {
			return false
		}
		switch v := a.(type) {
		case float64:
			want, ok := r.Value.(float64)
			if !ok {
				return false
			}
			if r.Operator == OpGreaterThan {
				return v > want
			}
			return v < want
		case string:
			want, ok := r.Value.(string)
			if !ok {
				return false
			}
			left, err1 := time.Parse(time.DateOnly, v)
			right, err2 := time.Parse(time.DateOnly, want)
			if err1 != nil || err2 != nil {
				return false
			}
			if r.Operator == OpGreaterThan {
				return left.After(right)
			}
			return left.Before(right)
		}
	}
	return false
}

func answerEmpty(v any) bool {
	switch value := v.(type) {
	case nil:
		return true
	case string:
		return value == ""
	case []any:
		return len(value) == 0
	case bool:
		return !value
	default:
		return false
	}
}

// ValidateAnswers checks a submission against the form fields.
// Returns the cleaned answers to store and a list of errors (empty = valid).
// phonePattern is E.164: "+", a country code not starting with 0, at most 15 digits.
// The minimum (8 digits) leaves room for short national numbers of small countries.
const maxHiddenLength = 1000

var phonePattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

func ValidateAnswers(fields []Field, answers map[string]any) (map[string]any, []string) {
	cleaned := make(map[string]any)
	var errs []string
	known := make(map[string]bool, len(fields))
	for _, f := range fields {
		if f.Type != FieldPage && f.Type != FieldBlock {
			known[f.ID] = true
		}
	}
	for key := range answers {
		if !known[key] {
			errs = append(errs, fmt.Sprintf("answers.%s: unknown field", key))
		}
	}
	sort.Strings(errs)

	add := func(id, message string) {
		errs = append(errs, fmt.Sprintf("answers.%s: %s", id, message))
	}
	// Questions on a hidden page are hidden too.
	pageVisible := true
	for _, f := range fields {
		if f.Type == FieldPage {
			pageVisible = EvaluateCondition(f.Condition, cleaned)
			continue
		}
		if f.Type == FieldBlock {
			continue
		}
		if f.Type == FieldHidden {
			// Hidden fields are always kept, even on a page hidden by a condition.
			if s, ok := answers[f.ID].(string); ok && s != "" {
				cleaned[f.ID] = s
			} else if v, exists := answers[f.ID]; exists && v != nil && !answerEmpty(v) {
				add(f.ID, "has invalid value")
			}
			if s, ok := cleaned[f.ID].(string); ok && len([]rune(s)) > maxHiddenLength {
				delete(cleaned, f.ID)
				add(f.ID, fmt.Sprintf("must be at most %d characters", maxHiddenLength))
			}
			continue
		}
		if !pageVisible || !EvaluateCondition(f.Condition, cleaned) {
			continue
		}
		value, exists := answers[f.ID]
		if !exists || value == nil || answerEmpty(value) {
			if f.Required {
				add(f.ID, "is required")
			}
			continue
		}

		valid := true
		validationMessage := ""
		switch f.Type {
		case FieldShortText, FieldLongText:
			_, valid = value.(string)
		case FieldEmail:
			var s string
			s, valid = value.(string)
			if valid {
				var address *mail.Address
				address, err := mail.ParseAddress(s)
				valid = err == nil && address.Address == s
			}
		case FieldPhone:
			var s string
			s, valid = value.(string)
			valid = valid && phonePattern.MatchString(s)
		case FieldNumber:
			var n float64
			n, valid = value.(float64)
			if valid && (f.Display == "stars" || f.Display == "nps" || f.Display == "faces") && n != float64(int64(n)) {
				valid = false
			}
			if valid && f.Min != nil && n < *f.Min {
				valid = false
				validationMessage = fmt.Sprintf("must be >= %v", *f.Min)
			}
			if valid && f.Max != nil && n > *f.Max {
				valid = false
				validationMessage = fmt.Sprintf("must be <= %v", *f.Max)
			}
		case FieldDate:
			var s string
			s, valid = value.(string)
			if valid {
				_, err := time.Parse(time.DateOnly, s)
				valid = err == nil
			}
		case FieldSingleChoice:
			var s string
			s, valid = value.(string)
			if valid {
				valid = slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == s })
			}
		case FieldMultipleChoice:
			var list []any
			list, valid = value.([]any)
			seen := make(map[string]bool)
			if valid {
				for _, item := range list {
					s, ok := item.(string)
					if !ok || seen[s] || !slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == s }) {
						valid = false
						break
					}
					seen[s] = true
				}
			}
		case FieldCheckbox:
			var checked bool
			checked, valid = value.(bool)
			if valid && f.Required && !checked {
				valid = false
				add(f.ID, "is required")
			}
		default:
			valid = false
		}

		if !valid {
			if validationMessage != "" {
				add(f.ID, validationMessage)
			} else {
				add(f.ID, "has invalid value")
			}
			continue
		}
		if isText(f.Type) {
			s := value.(string)
			length := len([]rune(s))
			if f.MinLength != nil && length < *f.MinLength {
				add(f.ID, fmt.Sprintf("must be at least %d characters", *f.MinLength))
				continue
			}
			max := 1000
			if f.Type == FieldLongText {
				max = 10000
			}
			if f.MaxLength != nil {
				max = *f.MaxLength
			}
			if length > max {
				add(f.ID, fmt.Sprintf("must be at most %d characters", max))
				continue
			}
		}
		cleaned[f.ID] = value
	}
	return cleaned, errs
}
