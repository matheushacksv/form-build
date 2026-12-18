package handlers

import (
	"encoding/json"
	"form/internal/models"
	"testing"
)

func TestIntegrationFieldIDsValidation(t *testing.T) {
	fields := []models.Field{{ID: "nome"}, {ID: "email"}}
	cases := []struct {
		name string
		cfg  string
		ok   bool
	}{
		{"valid", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.email"},{"field_id":"meta.utm_source","target":"deal.custom:abc"},{"field_id":"email","target":"deal.custom:def"}],"owner":{"mode":"round_robin","user_ids":[1,2]}}`, true},
		{"legacy", `{"name_field":"nome","email_field":"email"}`, true},
		{"single ok", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"single","user_ids":[5]}}`, true},
		{"no name", `{"mappings":[{"field_id":"email","target":"person.email"}]}`, false},
		{"two names", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.name"}]}`, false},
		{"unknown field", `{"mappings":[{"field_id":"zzz","target":"person.name"}]}`, false},
		{"lead score", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"score.points","target":"deal.value"},{"field_id":"score.level","target":"deal.custom:a"}]}`, true},
		{"unknown meta", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"meta.foo","target":"deal.custom:a"}]}`, false},
		{"dup target", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.email"},{"field_id":"nome","target":"person.email"}]}`, false},
		{"bad target", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"person.age"}]}`, false},
		{"empty custom key", `{"mappings":[{"field_id":"nome","target":"person.name"},{"field_id":"email","target":"deal.custom:"}]}`, false},
		{"bad mode", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"random","user_ids":[1]}}`, false},
		{"single two ids", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"single","user_ids":[1,2]}}`, false},
		{"rr one id", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"round_robin","user_ids":[1]}}`, false},
		{"negative id", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"round_robin","user_ids":[1,-2]}}`, false},
		{"fractional id", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"round_robin","user_ids":[1,2.5]}}`, false},
		{"dup ids", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":{"mode":"round_robin","user_ids":[1,1]}}`, false},
		{"owner not object", `{"mappings":[{"field_id":"nome","target":"person.name"}],"owner":"x"}`, false},
	}
	for _, tc := range cases {
		var cfg map[string]any
		if err := json.Unmarshal([]byte(tc.cfg), &cfg); err != nil {
			t.Fatal(err)
		}
		if err := IntegrationFieldIDs(fields, cfg); (err == nil) != tc.ok {
			t.Errorf("%s: err=%v want ok=%v", tc.name, err, tc.ok)
		}
	}
}

func TestValidateWeights(t *testing.T) {
	ok := []any{37.5, 37.5, 25.0}
	if err := validateWeights(ok, "round_robin", 3); err != nil {
		t.Fatal(err)
	}
	bad := []struct {
		raw  any
		mode string
		n    int
	}{
		{ok, "single", 3},
		{ok, "round_robin", 2},
		{[]any{50.0, 49.0}, "round_robin", 2},
		{[]any{100.0, 0.0}, "round_robin", 2},
		{[]any{33.333, 66.667}, "round_robin", 2},
		{[]any{"a", 50.0}, "round_robin", 2},
	}
	for i, b := range bad {
		if validateWeights(b.raw, b.mode, b.n) == nil {
			t.Errorf("case %d accepted", i)
		}
	}
}
