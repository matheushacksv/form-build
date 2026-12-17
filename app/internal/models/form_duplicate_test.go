package models

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDuplicateTitle(t *testing.T) {
	if got := DuplicateTitle("Pesquisa"); got != "Cópia de Pesquisa" {
		t.Fatalf("got %q", got)
	}
	if got := DuplicateTitle(""); got != "Cópia de " {
		t.Fatalf("got %q", got)
	}
	long := DuplicateTitle(strings.Repeat("é", MaxTitleLen))
	if n := utf8.RuneCountInString(long); n != MaxTitleLen || !utf8.ValidString(long) {
		t.Fatalf("len %d valid=%v", n, utf8.ValidString(long))
	}
	if !strings.HasPrefix(long, "Cópia de é") {
		t.Fatalf("got %q", long)
	}
}
