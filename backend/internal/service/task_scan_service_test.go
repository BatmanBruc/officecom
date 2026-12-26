package service

import "testing"

func TestProductCompletionActionLabel(t *testing.T) {
	cases := map[string]string{
		"toner": "Заправка",
	}
	for code, want := range cases {
		if got := productCompletionActionLabel(code); got != want {
			t.Fatalf("productCompletionActionLabel(%q) = %q, want %q", code, got, want)
		}
	}
	for _, code := range []string{"chip", "blade", "roller", "unknown"} {
		if got := productCompletionActionLabel(code); got != "Установка" {
			t.Fatalf("productCompletionActionLabel(%q) = %q, want Установка", code, got)
		}
	}
}
