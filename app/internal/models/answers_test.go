package models

import (
	"reflect"
	"strings"
	"testing"
)

func TestEvaluateConditionOperators(t *testing.T) {
	cases := []struct {
		name          string
		typ           FieldType
		op            Operator
		answer, value any
		want          bool
	}{
		{"text equals", FieldShortText, OpEquals, "hello", "hello", true},
		{"text not equals", FieldLongText, OpNotEquals, "hello", "no", true},
		{"text contains insensitive", FieldEmail, OpContains, "A@B.COM", "a@b", true},
		{"text not contains empty", FieldShortText, OpNotContains, "", "x", true},
		{"text empty", FieldShortText, OpIsEmpty, nil, nil, true},
		{"text not empty", FieldShortText, OpIsNotEmpty, "x", nil, true},
		{"number equals", FieldNumber, OpEquals, float64(3), float64(3), true},
		{"number not equals", FieldNumber, OpNotEquals, float64(3), float64(2), true},
		{"number greater", FieldNumber, OpGreaterThan, float64(3), float64(2), true},
		{"number less", FieldNumber, OpLessThan, float64(1), float64(2), true},
		{"number empty", FieldNumber, OpIsEmpty, nil, nil, true},
		{"number not empty", FieldNumber, OpIsNotEmpty, float64(1), nil, true},
		{"date equals", FieldDate, OpEquals, "2026-01-01", "2026-01-01", true},
		{"date not equals", FieldDate, OpNotEquals, "2026-01-01", "2026-01-02", true},
		{"date greater", FieldDate, OpGreaterThan, "2026-01-02", "2026-01-01", true},
		{"date less", FieldDate, OpLessThan, "2026-01-01", "2026-01-02", true},
		{"date empty", FieldDate, OpIsEmpty, nil, nil, true},
		{"date not empty", FieldDate, OpIsNotEmpty, "2026-01-01", nil, true},
		{"single equals", FieldSingleChoice, OpEquals, "yes", "yes", true},
		{"single not equals", FieldSingleChoice, OpNotEquals, "no", "yes", true},
		{"single empty", FieldSingleChoice, OpIsEmpty, nil, nil, true},
		{"single not empty", FieldSingleChoice, OpIsNotEmpty, "yes", nil, true},
		{"multiple contains", FieldMultipleChoice, OpContains, []any{"yes", "no"}, "no", true},
		{"multiple not contains", FieldMultipleChoice, OpNotContains, []any{"yes"}, "no", true},
		{"multiple empty", FieldMultipleChoice, OpIsEmpty, []any{}, nil, true},
		{"multiple not empty", FieldMultipleChoice, OpIsNotEmpty, []any{"yes"}, nil, true},
		{"checkbox equals", FieldCheckbox, OpEquals, true, true, true},
		{"checkbox not equals", FieldCheckbox, OpNotEquals, false, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateCondition(&Condition{Logic: LogicAll, Rules: []Rule{{Field: "a", Operator: tc.op, Value: tc.value}}}, map[string]any{"a": tc.answer})
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluateConditionMissingCheckboxIsFalse(t *testing.T) {
	for _, tc := range []struct {
		operator Operator
		value    bool
		want     bool
	}{{OpEquals, false, true}, {OpNotEquals, true, true}} {
		condition := &Condition{Logic: LogicAll, Rules: []Rule{{Field: "agree", Operator: tc.operator, Value: tc.value}}}
		if got := EvaluateCondition(condition, nil); got != tc.want {
			t.Errorf("%s missing checkbox = %v, want %v", tc.operator, got, tc.want)
		}
	}
	fields := []Field{
		{ID: "agree", Type: FieldCheckbox},
		{ID: "why", Type: FieldShortText, Required: true, Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "agree", Operator: OpEquals, Value: false}}}},
	}
	_, errs := ValidateAnswers(fields, map[string]any{"agree": false})
	if !reflect.DeepEqual(errs, []string{"answers.why: is required"}) {
		t.Fatalf("got %v", errs)
	}
}

func TestEvaluateConditionLogicAndWrongTypes(t *testing.T) {
	rules := []Rule{{Field: "a", Operator: OpEquals, Value: "x"}, {Field: "b", Operator: OpEquals, Value: "y"}}
	answers := map[string]any{"a": "x", "b": "n"}
	if !EvaluateCondition(nil, nil) || !EvaluateCondition(&Condition{Logic: LogicAny, Rules: rules}, answers) || EvaluateCondition(&Condition{Logic: LogicAll, Rules: rules}, answers) {
		t.Fatal("nil/all/any logic mismatch")
	}
	if EvaluateCondition(&Condition{Logic: LogicAll, Rules: []Rule{{Field: "a", Operator: OpEquals, Value: float64(1)}}}, answers) {
		t.Fatal("wrong answer type matched")
	}
	if EvaluateCondition(&Condition{Logic: LogicAll, Rules: []Rule{{Field: "missing", Operator: OpNotEquals, Value: "x"}}}, nil) != true {
		t.Fatal("empty non-checkbox not_equals should be true")
	}
	if EvaluateCondition(&Condition{Logic: LogicAll, Rules: []Rule{{Field: "missing", Operator: OpGreaterThan, Value: float64(0)}}}, nil) {
		t.Fatal("empty greater_than should be false")
	}
}

func TestValidateAnswersConditionsAndHidden(t *testing.T) {
	fields := []Field{
		{ID: "a", Type: FieldCheckbox},
		{ID: "b", Type: FieldShortText, Required: true, Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "a", Operator: OpEquals, Value: true}}}},
		{ID: "c", Type: FieldShortText, Required: true, Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "b", Operator: OpIsNotEmpty}}}},
	}
	clean, errs := ValidateAnswers(fields, map[string]any{"a": false, "b": "hidden", "c": "hidden", "extra": 1})
	if len(errs) != 1 || errs[0] != "answers.extra: unknown field" || len(clean) != 0 {
		t.Fatalf("clean=%v errs=%v", clean, errs)
	}
	clean, errs = ValidateAnswers(fields, map[string]any{"a": true, "b": "visible", "c": "shown"})
	if len(errs) != 0 || len(clean) != 3 {
		t.Fatalf("clean=%v errs=%v", clean, errs)
	}
}

func TestValidateAnswersTypesAndLimits(t *testing.T) {
	minLen, maxLen := 2, 3
	min, max := float64(1), float64(5)
	choice := []Option{{Value: "x"}, {Value: "y"}}
	cases := []struct {
		name   string
		field  Field
		answer any
		want   string
	}{
		{"text type", Field{ID: "f", Type: FieldShortText}, float64(2), "invalid value"},
		{"email invalid", Field{ID: "f", Type: FieldEmail}, "bad", "invalid value"},
		{"phone no plus", Field{ID: "f", Type: FieldPhone}, "5511999998888", "invalid value"},
		{"phone formatted", Field{ID: "f", Type: FieldPhone}, "+55 (11) 99999-8888", "invalid value"},
		{"phone too long", Field{ID: "f", Type: FieldPhone}, "+5511999998888777", "invalid value"},
		{"phone type", Field{ID: "f", Type: FieldPhone}, float64(5511), "invalid value"},
		{"number type", Field{ID: "f", Type: FieldNumber}, "2", "invalid value"},
		{"number min", Field{ID: "f", Type: FieldNumber, Min: &min}, float64(0), "must be >= 1"},
		{"number max", Field{ID: "f", Type: FieldNumber, Max: &max}, float64(6), "must be <= 5"},
		{"date invalid", Field{ID: "f", Type: FieldDate}, "2026-02-30", "invalid value"},
		{"single type", Field{ID: "f", Type: FieldSingleChoice, Options: choice}, []any{"x"}, "invalid value"},
		{"single option", Field{ID: "f", Type: FieldSingleChoice, Options: choice}, "z", "invalid value"},
		{"multiple type", Field{ID: "f", Type: FieldMultipleChoice, Options: choice}, "x", "invalid value"},
		{"multiple duplicate", Field{ID: "f", Type: FieldMultipleChoice, Options: choice}, []any{"x", "x"}, "invalid value"},
		{"multiple option", Field{ID: "f", Type: FieldMultipleChoice, Options: choice}, []any{"z"}, "invalid value"},
		{"checkbox type", Field{ID: "f", Type: FieldCheckbox}, "true", "invalid value"},
		{"length min", Field{ID: "f", Type: FieldShortText, MinLength: &minLen}, "a", "at least 2"},
		{"length max", Field{ID: "f", Type: FieldShortText, MaxLength: &maxLen}, "abcd", "at most 3"},
	}
	_, errs := ValidateAnswers([]Field{{ID: "n", Type: FieldNumber, Max: &max}}, map[string]any{"n": float64(6)})
	if !reflect.DeepEqual(errs, []string{"answers.n: must be <= 5"}) {
		t.Fatalf("number range errors = %v", errs)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errs := ValidateAnswers([]Field{tc.field}, map[string]any{"f": tc.answer})
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Fatalf("want %q in %v", tc.want, errs)
			}
		})
	}
	for _, tc := range []struct {
		typ    FieldType
		length int
	}{{FieldShortText, 1001}, {FieldEmail, 1001}, {FieldLongText, 10001}} {
		_, errs := ValidateAnswers([]Field{{ID: "f", Type: tc.typ}}, map[string]any{"f": strings.Repeat("a", tc.length)})
		if len(errs) == 0 {
			t.Errorf("%s default cap not enforced", tc.typ)
		}
	}
}

func TestValidateAnswersRequiredAndEmail(t *testing.T) {
	fields := []Field{{ID: "required", Type: FieldShortText, Required: true}, {ID: "check", Type: FieldCheckbox, Required: true}, {ID: "email", Type: FieldEmail}}
	clean, errs := ValidateAnswers(fields, map[string]any{"required": "", "check": false, "email": "a@example.com"})
	if !reflect.DeepEqual(errs, []string{"answers.required: is required", "answers.check: is required"}) || len(clean) != 1 || clean["email"] != "a@example.com" {
		t.Fatalf("clean=%v errs=%v", clean, errs)
	}
	_, errs = ValidateAnswers([]Field{{ID: "email", Type: FieldEmail}}, map[string]any{"email": "Name <a@example.com>"})
	if len(errs) == 0 {
		t.Fatal("display name email should be rejected")
	}
}

func TestValidateAnswersUnknownErrorsSorted(t *testing.T) {
	_, errs := ValidateAnswers(nil, map[string]any{"z": true, "a": false, "m": nil})
	want := []string{"answers.a: unknown field", "answers.m: unknown field", "answers.z: unknown field"}
	if !reflect.DeepEqual(errs, want) {
		t.Fatalf("got %v, want %v", errs, want)
	}
}

func TestValidateAnswersPages(t *testing.T) {
	fields := []Field{
		{ID: "has_pet", Type: FieldSingleChoice, Label: "Has pet?", Required: true,
			Options: []Option{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}},
		{ID: "pet_page", Type: FieldPage, Label: "Your pet",
			Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "has_pet", Operator: OpEquals, Value: "yes"}}}},
		{ID: "pet_name", Type: FieldShortText, Label: "Name", Required: true},
		{ID: "end", Type: FieldPage, Label: "Done"},
		{ID: "comment", Type: FieldLongText, Label: "Comment"},
	}
	if errs := ValidateFields(fields); len(errs) > 0 {
		t.Fatalf("definition should be valid: %v", errs)
	}

	// Hidden page: its required question is skipped and its answers dropped.
	cleaned, errs := ValidateAnswers(fields, map[string]any{"has_pet": "no", "pet_name": "Rex", "comment": "hi"})
	if len(errs) > 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if _, ok := cleaned["pet_name"]; ok || cleaned["comment"] != "hi" {
		t.Fatalf("cleaned = %v", cleaned)
	}

	// Visible page: its required question applies.
	_, errs = ValidateAnswers(fields, map[string]any{"has_pet": "yes"})
	if len(errs) != 1 || errs[0] != "answers.pet_name: is required" {
		t.Fatalf("errs = %v", errs)
	}

	// A page id is not an answerable field.
	_, errs = ValidateAnswers(fields, map[string]any{"has_pet": "no", "end": "x"})
	if len(errs) != 1 || errs[0] != "answers.end: unknown field" {
		t.Fatalf("errs = %v", errs)
	}
}

func TestValidateFieldsPages(t *testing.T) {
	q := Field{ID: "q", Type: FieldShortText, Label: "Q"}
	cases := map[string]struct {
		fields []Field
		want   string
	}{
		"empty page at end":   {[]Field{q, {ID: "p", Type: FieldPage}}, "page has no questions"},
		"two pages in a row":  {[]Field{{ID: "p1", Type: FieldPage}, {ID: "p2", Type: FieldPage}, q}, "page has no questions"},
		"page with required":  {[]Field{{ID: "p", Type: FieldPage, Required: true}, q}, "only accepts"},
		"rule targets a page": {[]Field{{ID: "p", Type: FieldPage}, {ID: "q", Type: FieldShortText, Label: "Q", Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "p", Operator: OpIsEmpty}}}}}, "is a page"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			errs := ValidateFields(tc.fields)
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Fatalf("want %q in %v", tc.want, errs)
			}
		})
	}
}

func TestValidateAnswersPhoneValid(t *testing.T) {
	clean, errs := ValidateAnswers([]Field{{ID: "p", Type: FieldPhone}}, map[string]any{"p": "+5511999998888"})
	if len(errs) != 0 || clean["p"] != "+5511999998888" {
		t.Fatalf("clean=%v errs=%v", clean, errs)
	}
}

func TestValidateAnswersHidden(t *testing.T) {
	fields := []Field{
		{ID: "src", Type: FieldHidden, Label: "Src"},
		{ID: "p", Type: FieldPage, Label: "P", Condition: &Condition{Logic: LogicAll,
			Rules: []Rule{{Field: "src", Operator: OpEquals, Value: "never"}}}},
		{ID: "h2", Type: FieldHidden, Label: "H2"},
		{ID: "q", Type: FieldShortText, Label: "Q", Required: true},
	}
	cleaned, errs := ValidateAnswers(fields, map[string]any{"src": "insta", "h2": "kept"})
	if len(errs) != 0 {
		t.Fatalf("unexpected %v", errs)
	}
	if cleaned["src"] != "insta" || cleaned["h2"] != "kept" {
		t.Fatalf("hidden answers lost: %v", cleaned)
	}
	_, errs = ValidateAnswers(fields, map[string]any{"src": float64(1), "q": "x"})
	if len(errs) != 1 || !strings.Contains(errs[0], "answers.src: has invalid value") {
		t.Fatalf("got %v", errs)
	}
	_, errs = ValidateAnswers(fields, map[string]any{"src": strings.Repeat("a", 1001), "q": "x"})
	if len(errs) != 1 || !strings.Contains(errs[0], "answers.src: must be at most 1000") {
		t.Fatalf("got %v", errs)
	}
	cleaned, errs = ValidateAnswers(fields, map[string]any{"q": "x"})
	if len(errs) != 0 || cleaned["src"] != nil {
		t.Fatalf("optional hidden: %v %v", cleaned, errs)
	}
}

func TestValidateAnswersSkipsBlocksAndChecksDisplayWholeNumbers(t *testing.T) {
	fields := []Field{{ID: "b", Type: FieldBlock, Required: true}, {ID: "rating", Type: FieldNumber, Label: "Rating", Required: true, Display: "stars", Min: floatPtr(1), Max: floatPtr(5)}, {ID: "later", Type: FieldShortText, Label: "Later", Required: true}}
	_, errs := ValidateAnswers(fields, map[string]any{"b": "answer", "rating": 2.5})
	joined := strings.Join(errs, "\n")
	for _, want := range []string{"answers.b: unknown field", "answers.rating: has invalid value", "answers.later: is required"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %q in %v", want, errs)
		}
	}
}
