package main

import (
	"os"
	"sort"
	"testing"
)

// PR2 registry correctness (Din 2026-12-29/30): 201 entities, 178
// ranked, 23 Not Ranked (Vatican plus micro/small entities — excluded
// from the ranking, never from the data), six named inclusions.
func TestCountryRegistryCounts(t *testing.T) {
	if len(Countries) != 201 {
		t.Fatalf("registry has %d entities, want 201", len(Countries))
	}
	ranked := RankedCountries()
	if len(ranked) != 178 {
		t.Fatalf("ranked %d, want 178", len(ranked))
	}
	if got := len(Countries) - len(ranked); got != 23 {
		t.Fatalf("not ranked %d, want 23", got)
	}
}

func TestCountryRegistryUniqueAndSorted(t *testing.T) {
	codes := map[string]bool{}
	names := map[string]bool{}
	for _, c := range Countries {
		if codes[c.Code] {
			t.Fatalf("duplicate code %q", c.Code)
		}
		if names[c.Name] {
			t.Fatalf("duplicate name %q", c.Name)
		}
		codes[c.Code] = true
		names[c.Name] = true
	}
	if !sort.SliceIsSorted(Countries, func(i, j int) bool {
		return Countries[i].Name < Countries[j].Name
	}) {
		t.Fatal("registry is not sorted by name")
	}
}

func TestCountryRegistryInclusionsAndExclusion(t *testing.T) {
	for _, code := range []string{"tw", "xk", "eh", "xs", "gl", "pr", "ps"} {
		c, ok := CountryByCode(code)
		if !ok {
			t.Fatalf("inclusion %q missing from registry", code)
		}
		if !c.Ranked {
			t.Fatalf("inclusion %q (%s) should be ranked", code, c.Name)
		}
	}
	// Excluded from the ranking, never from the data (Din 2026-12-30):
	// the Vatican is in the registry, Not Ranked, with its own page.
	va, ok := CountryByCode("va")
	if !ok {
		t.Fatal("Vatican (va) must be in the registry")
	}
	if va.Ranked {
		t.Fatal("Vatican (va) must be Not Ranked")
	}
	// Borderline small entities Din moved out of the ranking 2026-12-30.
	for _, code := range []string{"bb", "ki", "ws", "st", "sc", "lc", "vu"} {
		c, ok := CountryByCode(code)
		if !ok || c.Ranked {
			t.Fatalf("%q (%s) should be in the registry, Not Ranked", code, c.Name)
		}
	}
}

// Every registry entity has flag derivatives, except Somaliland (xs),
// the single known gap. Adding its asset must update this test.
func TestCountryRegistryFlagAssets(t *testing.T) {
	var missing []string
	for _, c := range Countries {
		if _, err := os.Stat("web/static/flags/" + c.Code + "-240.webp"); err != nil {
			missing = append(missing, c.Code)
		}
	}
	if len(missing) != 1 || missing[0] != "xs" {
		t.Fatalf("entities without flag assets: %v, want exactly [xs]", missing)
	}
}

// The sample edition must only use registry entities, with matching names.
func TestSampleEditionUsesRegistry(t *testing.T) {
	for _, e := range sampleEdition().Entries {
		c, ok := CountryByCode(e.Code)
		if !ok {
			t.Fatalf("sample entry %q (%s) not in registry", e.Code, e.Name)
		}
		if c.Name != e.Name {
			t.Fatalf("sample entry %q name %q, registry name %q", e.Code, e.Name, c.Name)
		}
		if !c.Ranked {
			t.Fatalf("sample entry %q (%s) is Not Ranked", e.Code, e.Name)
		}
	}
}
