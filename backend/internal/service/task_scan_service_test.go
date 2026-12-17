package service

import "testing"

func TestProductInstallAction(t *testing.T) {
	cases := map[string]string{
		"chip":           "установка чипа",
		"toner":          "установка тонера",
		"drum":           "установка барабана",
		"photoreceptor":  "установка фотовала",
		"roller":         "установка ролика заряда",
		"blade":          "установка ракеля",
		"doctor_blade":   "установка дозирующего лезвия",
		"magnetic_shaft": "установка магнитного вала",
		"cartridge":      "установка картриджа",
	}
	for code, want := range cases {
		if got := productInstallAction(code); got != want {
			t.Fatalf("productInstallAction(%q) = %q, want %q", code, got, want)
		}
	}
	if got := productInstallAction("unknown"); got != "" {
		t.Fatalf("productInstallAction(unknown) = %q, want empty", got)
	}
}
