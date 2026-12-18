package models

import (
	"fmt"
	"strings"
	"testing"
)

func TestValidateEffect(t *testing.T) {
	add := func(path, format string, args ...any) { t.Errorf("unexpected %s: %s", path, format) }
	validateEffect(nil, "effect", add)
	validateEffect(&Effect{Kind: "emoji", Emoji: "🎉"}, "effect", add)
	for _, tc := range []struct {
		effect Effect
		want   string
	}{
		{Effect{Kind: "wat"}, `effect.kind: unknown effect "wat"`},
		{Effect{Kind: "emoji"}, "effect.emoji: is required"},
		{Effect{Kind: "emoji", Emoji: strings.Repeat("🎉", 17)}, "effect.emoji: must be at most 16 characters"},
		{Effect{Kind: "money", Emoji: "🎉"}, "effect.emoji: only allowed for emoji"},
	} {
		var got []string
		validateEffect(&tc.effect, "effect", func(p, f string, a ...any) { got = append(got, p+": "+formatTest(f, a...)) })
		if !strings.Contains(strings.Join(got, "\n"), tc.want) {
			t.Errorf("want %q in %v", tc.want, got)
		}
	}
}

func formatTest(format string, args ...any) string { return fmt.Sprintf(format, args...) }

func TestValidateEffectsReactionsAndBlocks(t *testing.T) {
	valid := []Field{
		{ID: "n", Type: FieldNumber, Label: "N"},
		{ID: "p", Type: FieldPage, Effect: &Effect{Kind: "confetti"}},
		{ID: "c", Type: FieldBlock, Block: &Block{Kind: BlockCalculator, Calc: &Calc{Field: "n", Steps: []CalcStep{{Op: "divide", Value: testFloatPtr(2)}}}, Prefix: strings.Repeat("x", 12), Suffix: strings.Repeat("x", 30)}},
		{ID: "g", Type: FieldBlock, Block: &Block{Kind: BlockGift, Text: "Brinde", Play: "wheel"}},
		{ID: "s", Type: FieldSingleChoice, Label: "Pick", Options: []Option{{Value: "a", Label: "A", Effect: &Effect{Kind: "emoji", Emoji: "🎉"}, Reaction: strings.Repeat("x", 80)}}},
	}
	if got := ValidateFields(valid); len(got) != 0 {
		t.Fatalf("valid fields: %v", got)
	}
	invalid := []Field{
		{ID: "n", Type: FieldNumber, Label: "N"},
		{ID: "x", Type: FieldShortText, Label: "X", Effect: &Effect{Kind: "money"}},
		{ID: "m", Type: FieldMultipleChoice, Label: "M", Options: []Option{{Value: "a", Label: "A", Reaction: strings.Repeat("x", 81)}}},
		{ID: "b", Type: FieldBlock, Effect: &Effect{Kind: "money"}, Block: &Block{Kind: BlockCalculator, Calc: &Calc{Field: "x", Steps: []CalcStep{{Op: "wat"}, {Op: "divide", Value: testFloatPtr(0)}, {Op: "add", Field: "later"}, {}, {Op: "add", Value: testFloatPtr(1), Field: "n"}, {Op: "subtract", Value: testFloatPtr(1)}, {Op: "percent", Value: testFloatPtr(10)}}}, Prefix: strings.Repeat("x", 13), Suffix: strings.Repeat("x", 31)}},
		{ID: "g", Type: FieldBlock, Block: &Block{Kind: BlockGift, Play: "bad", Calc: &Calc{Field: "n"}}},
		{ID: "g2", Type: FieldBlock, Block: &Block{Kind: BlockGift, Play: "scratch"}},
		{ID: "c2", Type: FieldBlock, Block: &Block{Kind: BlockCalculator}},
		{ID: "later", Type: FieldNumber, Label: "Later"},
	}
	got := strings.Join(ValidateFields(invalid), "\n")
	for _, want := range []string{
		"fields[1].effect: only allowed for page", "fields[2].options[0].reaction: only allowed for single_choice", "fields[2].options[0].reaction: must be at most 80 characters",
		"fields[3]: a block only accepts id, content and condition", "fields[3].block.calc.field: must be a number question defined before this one",
		"fields[3].block.calc.steps[0].op: unknown operation \"wat\"", "fields[3].block.calc.steps[1].value: must not be zero",
		"fields[3].block.calc.steps[2].field: must be a number question defined before this one", "fields[3].block.prefix: must be at most 12 characters", "fields[3].block.suffix: must be at most 30 characters",
		"fields[3].block.calc.steps: at most 6 steps allowed", "fields[3].block.calc.steps[3]: needs a value or a question", "fields[3].block.calc.steps[4]: needs a value or a question",
		"fields[4].block.calc: not used by gift", "fields[4].block.play: must be scratch or wheel", "fields[5].block.text: is required", "fields[6].block.calc: is required",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func testFloatPtr(v float64) *float64 { return &v }

func TestValidateEndingEffectAndSettingsProgress(t *testing.T) {
	if got := ValidateEnding(Ending{Effect: &Effect{Kind: "emoji", Emoji: "🎉"}}); len(got) != 0 {
		t.Fatalf("valid ending: %v", got)
	}
	if got := ValidateEnding(Ending{Type: EndingRedirect, RedirectURL: "https://example.com", Effect: &Effect{Kind: "bad"}}); len(got) != 0 {
		t.Fatalf("redirect ignores effect: %v", got)
	}
	if got := ValidateEnding(Ending{Effect: &Effect{Kind: "emoji"}}); len(got) != 1 || got[0] != "ending.effect.emoji: is required" {
		t.Fatalf("ending effect: %v", got)
	}
	if got := ValidateSettings(Settings{ProgressStyle: "bad", ProgressEmoji: strings.Repeat("🎉", 17)}); len(got) != 2 || got[0] != "settings.progress_style: must be empty, runner or piggy" || got[1] != "settings.progress_emoji: must be at most 16 characters" {
		t.Fatalf("settings: %v", got)
	}
	if got := ValidateSettings(Settings{ProgressStyle: "runner", ProgressEmoji: strings.Repeat("🎉", 16)}); len(got) != 0 {
		t.Fatalf("valid settings: %v", got)
	}
}
