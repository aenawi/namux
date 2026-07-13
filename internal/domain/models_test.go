package domain

import (
	"testing"
)

func TestNormalizeExtension(t *testing.T) {
	cases := map[string]string{
		"COM":   "com",
		".io":   "io",
		"co.uk": "co-uk",
		"co-uk": "co-uk",
		" .AI ": "ai",
	}
	for in, want := range cases {
		if got := NormalizeExtension(in); got != want {
			t.Errorf("NormalizeExtension(%q)=%q want %q", in, got, want)
		}
	}
}

func TestParseDomains(t *testing.T) {
	got := ParseDomains("io, com, AI")
	want := []string{"io", "com", "ai"}
	if len(got) != len(want) {
		t.Fatalf("len=%d want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d]=%q want %q", i, got[i], want[i])
		}
	}
}

func TestGenerateRequestDefaultsAndValidate(t *testing.T) {
	r := GenerateRequest{Keywords: " coffee "}
	r.Defaults()
	if r.Style != StyleBrandable {
		t.Errorf("style default = %q", r.Style)
	}
	if r.Random != RandomMedium {
		t.Errorf("random default = %q", r.Random)
	}
	if len(r.Extensions) != 1 || r.Extensions[0] != "com" {
		t.Errorf("extensions = %v", r.Extensions)
	}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}

	bad := GenerateRequest{Keywords: "x", Style: "nope", Random: "medium"}
	bad.Defaults()
	if err := bad.Validate(); err == nil {
		t.Fatal("expected invalid style error")
	}
}

func TestToNameResult(t *testing.T) {
	nr := ToNameResult(Logo{
		BusinessName: "Brew Vibe",
		HasDomain:    true,
		Domains:      "io, com",
		ID:           "logo-1",
		Page:         0,
	})
	if nr.Name != "Brew Vibe" {
		t.Fatal(nr.Name)
	}
	if len(nr.AvailableTLDs) != 2 {
		t.Fatalf("tlds=%v", nr.AvailableTLDs)
	}
	if len(nr.SuggestedFQDNs) != 2 {
		t.Fatalf("fqdns=%v", nr.SuggestedFQDNs)
	}
	if nr.SuggestedFQDNs[0] != "brewvibe.io" {
		t.Errorf("fqdn0=%q", nr.SuggestedFQDNs[0])
	}
}
