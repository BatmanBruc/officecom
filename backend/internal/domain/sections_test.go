package domain

import "testing"

func TestNormalizeSections(t *testing.T) {
	got := NormalizeSections(RoleEngineer, []string{"orders", "unknown"})
	want := []string{"orders", "tasks"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("engineer sections = %#v, want %#v", got, want)
	}

	manager := NormalizeSections(RoleManager, nil)
	if len(manager) != 1 || manager[0] != string(SectionTasks) {
		t.Fatalf("manager empty sections = %#v, want only tasks", manager)
	}

	if got := NormalizeSections(RoleClient, []string{"tasks"}); len(got) != 0 {
		t.Fatalf("client sections = %#v, want empty", got)
	}
}
