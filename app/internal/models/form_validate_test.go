package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func parseFields(t *testing.T, s string) []Field {
	t.Helper()
	var f []Field
	if err := json.Unmarshal([]byte(s), &f); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return f
}

func TestValidateFieldsValid(t *testing.T) {
	fields := parseFields(t, `[
		{"id":"has_pet","type":"single_choice","label":"Has pet?","required":true,
		 "options":[{"value":"yes","label":"Yes"},{"value":"no","label":"No"}]},
		{"id":"age","type":"number","label":"Age","min":0,"max":130},
		{"id":"pet_name","type":"short_text","label":"Pet name","max_length":50,
		 "condition":{"logic":"all","rules":[
			{"field":"has_pet","operator":"equals","value":"yes"},
			{"field":"age","operator":"greater_than","value":17}]}},
		{"id":"notes","type":"long_text","label":"Notes",
		 "condition":{"logic":"any","rules":[{"field":"pet_name","operator":"is_not_empty"}]}}
	]`)
	if errs := ValidateFields(fields); len(errs) > 0 {
		t.Fatalf("expected valid, got %v", errs)
	}
}

func TestValidateFieldsErrors(t *testing.T) {
	cases := []struct {
		name, fields, want string
	}{
		{"bad id", `[{"id":"Bad Id","type":"short_text","label":"x"}]`, "fields[0].id"},
		{"duplicate id", `[{"id":"a","type":"short_text","label":"x"},{"id":"a","type":"short_text","label":"y"}]`, "duplicate id"},
		{"unknown type", `[{"id":"a","type":"color","label":"x"}]`, "unknown type"},
		{"missing label", `[{"id":"a","type":"short_text"}]`, "fields[0].label"},
		{"choice without options", `[{"id":"a","type":"single_choice","label":"x"}]`, "at least one option"},
		{"options on text", `[{"id":"a","type":"short_text","label":"x","options":[{"value":"v","label":"l"}]}]`, "only allowed for single_choice"},
		{"duplicate option", `[{"id":"a","type":"single_choice","label":"x","options":[{"value":"v","label":"l"},{"value":"v","label":"m"}]}]`, "duplicate value"},
		{"min > max", `[{"id":"a","type":"number","label":"x","min":5,"max":1}]`, "min must be <= max"},
		{"length on number", `[{"id":"a","type":"number","label":"x","max_length":3}]`, "min_length/max_length only"},
		{"forward reference", `[{"id":"a","type":"short_text","label":"x","condition":{"logic":"all","rules":[{"field":"b","operator":"is_empty"}]}},{"id":"b","type":"short_text","label":"y"}]`, "defined before"},
		{"self reference", `[{"id":"a","type":"short_text","label":"x","condition":{"logic":"all","rules":[{"field":"a","operator":"is_empty"}]}}]`, "defined before"},
		{"bad logic", `[{"id":"a","type":"short_text","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"xor","rules":[{"field":"a","operator":"is_empty"}]}}]`, "logic"},
		{"no rules", `[{"id":"a","type":"short_text","label":"x","condition":{"logic":"all","rules":[]}}]`, "at least one rule"},
		{"operator not for type", `[{"id":"a","type":"number","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"contains","value":1}]}}]`, "not supported"},
		{"value type mismatch", `[{"id":"a","type":"number","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"equals","value":"1"}]}}]`, "must be a number"},
		{"value not an option", `[{"id":"a","type":"single_choice","label":"x","options":[{"value":"yes","label":"Yes"}]},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"equals","value":"maybe"}]}}]`, "option values"},
		{"bad date", `[{"id":"a","type":"date","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"greater_than","value":"16/12/2026"}]}}]`, "YYYY-MM-DD"},
		{"value on is_empty", `[{"id":"a","type":"short_text","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"is_empty","value":"z"}]}}]`, "must be omitted"},
		{"checkbox needs bool", `[{"id":"a","type":"checkbox","label":"x"},{"id":"b","type":"short_text","label":"y","condition":{"logic":"all","rules":[{"field":"a","operator":"equals","value":"true"}]}}]`, "true or false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateFields(parseFields(t, tc.fields))
			if !strings.Contains(strings.Join(errs, "\n"), tc.want) {
				t.Fatalf("want error containing %q, got %v", tc.want, errs)
			}
		})
	}
}

func TestValidateFormRequiresTitle(t *testing.T) {
	errs := ValidateForm("  ", nil)
	if len(errs) != 1 || errs[0] != "title: is required" {
		t.Fatalf("got %v", errs)
	}
	if errs := ValidateForm("Ok", nil); len(errs) != 0 {
		t.Fatalf("got %v", errs)
	}
}

func TestHiddenFieldValidation(t *testing.T) {
	ok := ValidateFields([]Field{
		{ID: "utm", Type: FieldHidden, Label: "UTM"},
		{ID: "t", Type: FieldShortText, Label: "T", Condition: &Condition{Logic: LogicAll,
			Rules: []Rule{{Field: "utm", Operator: OpContains, Value: "insta"}}}},
	})
	if len(ok) != 0 {
		t.Fatalf("unexpected %v", ok)
	}
	req := true
	bad := strings.Join(ValidateFields([]Field{
		{ID: "a", Type: FieldHidden},
		{ID: "b", Type: FieldHidden, Label: "B", Required: req, Placeholder: "x"},
		{ID: "c", Type: FieldHidden, Label: "C", Options: []Option{{Value: "1", Label: "1"}}},
		{ID: "d", Type: FieldHidden, Label: "D", Condition: &Condition{Logic: LogicAll,
			Rules: []Rule{{Field: "a", Operator: OpIsEmpty}}}},
		{ID: "e", Type: FieldShortText, Label: "E", Condition: &Condition{Logic: LogicAll,
			Rules: []Rule{{Field: "a", Operator: OpGreaterThan, Value: "1"}}}},
	}), "\n")
	for _, want := range []string{"fields[0].label: is required", "fields[1]: a hidden field only accepts", "fields[2].options", "fields[3]: a hidden field only accepts", "fields[4].condition.rules[0].operator"} {
		if !strings.Contains(bad, want) {
			t.Fatalf("want %q in %q", want, bad)
		}
	}
}

func TestBlocksValidationAndPageWithOnlyBlocks(t *testing.T) {
	blocks := []Block{
		{Kind: BlockText, Title: "Hello"}, {Kind: BlockMedia, ImageURL: "https://example.com/a.png"},
		{Kind: BlockTestimonial, Text: "Quote"}, {Kind: BlockStats, Items: []BlockItem{{Title: "500"}}},
		{Kind: BlockBenefits, Items: []BlockItem{{Title: "Fast"}}}, {Kind: BlockFAQ, Items: []BlockItem{{Title: "Q", Text: "A"}}},
		{Kind: BlockLoading, Items: []BlockItem{{Title: "Wait"}}}, {Kind: BlockResult, Text: "Result"},
	}
	fields := []Field{{ID: "page", Type: FieldPage, Label: "Page"}}
	for i := range blocks {
		fields = append(fields, Field{ID: string(rune('a' + i)), Type: FieldBlock, Block: &blocks[i]})
	}
	if errs := ValidateFields(fields); len(errs) != 0 {
		t.Fatalf("valid blocks/page got %v", errs)
	}
	bad := ValidateFields([]Field{{ID: "a", Type: FieldBlock, Block: &Block{Kind: BlockText}}})
	if !strings.Contains(strings.Join(bad, "\n"), "fields[0].block.text: is required") {
		t.Fatalf("got %v", bad)
	}
	fields = []Field{{ID: "b", Type: FieldBlock, Block: &Block{Kind: BlockText, Text: "x"}}, {ID: "q", Type: FieldShortText, Label: "Q", Condition: &Condition{Logic: LogicAll, Rules: []Rule{{Field: "b", Operator: OpIsEmpty}}}}}
	if errs := ValidateFields(fields); !strings.Contains(strings.Join(errs, "\n"), `"b" is a block, not a question`) {
		t.Fatalf("got %v", errs)
	}
}

func TestNumberDisplayValidation(t *testing.T) {
	cases := []struct {
		field Field
		want  string
	}{
		{Field{ID: "n", Type: FieldShortText, Label: "N", Display: "stars"}, "only allowed for number"},
		{Field{ID: "n", Type: FieldNumber, Label: "N", Display: "x"}, `unknown display "x"`},
		{Field{ID: "n", Type: FieldNumber, Label: "N", Display: "stars"}, "needs min and max"},
		{Field{ID: "n", Type: FieldNumber, Label: "N", Display: "nps", Min: floatPtr(0), Max: floatPtr(10)}, ""},
	}
	for _, tc := range cases {
		errs := strings.Join(ValidateFields([]Field{tc.field}), "\n")
		if tc.want != "" && !strings.Contains(errs, tc.want) {
			t.Errorf("want %q, got %s", tc.want, errs)
		}
		if tc.want == "" && errs != "" {
			t.Errorf("valid display: %s", errs)
		}
	}
}

func floatPtr(v float64) *float64 { return &v }
