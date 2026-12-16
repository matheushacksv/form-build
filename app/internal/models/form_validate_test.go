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
