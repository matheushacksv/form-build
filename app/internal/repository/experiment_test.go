package repository

import (
	"form/internal/models"
	"testing"
)

func TestChooseExperimentVariant(t *testing.T) {
	tests := []struct {
		name, ab, want string
		draw           int
		calls          int
	}{
		{"sticky B", "exp.b", models.VariantB, 0, 0},
		{"sticky A", "exp.a", models.VariantA, 0, 0},
		{"draw B", "", models.VariantB, 49, 1},
		{"draw A", "other.a", models.VariantA, 50, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			got := ChooseExperimentVariant(tt.ab, "exp", 50, func(n int) int {
				calls++
				if n != 100 {
					t.Fatalf("draw bound=%d", n)
				}
				return tt.draw
			})
			if got != tt.want || calls != tt.calls {
				t.Fatalf("got %q, draw calls %d", got, calls)
			}
		})
	}
}
