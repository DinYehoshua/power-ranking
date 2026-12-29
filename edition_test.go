package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSampleEditionZones(t *testing.T) {
	ed := sampleEdition()
	if len(ed.Entries) != 56 {
		t.Fatalf("entries = %d, want 56", len(ed.Entries))
	}
	for i, e := range ed.Entries {
		if e.Rank != i+1 {
			t.Fatalf("entry %d rank = %d", i, e.Rank)
		}
	}
	secs := ed.sections()
	want := []struct {
		kind string
		n    int
	}{
		{"hero", 1}, {"cards", 6}, {"trio", 3}, {"chips", 5},
		{"chips", 9}, {"bucket", 11}, {"bucket", 11}, {"chips", 5}, {"rock", 5},
	}
	if len(secs) != len(want) {
		t.Fatalf("sections = %d, want %d", len(secs), len(want))
	}
	for i, w := range want {
		if secs[i].Kind != w.kind || len(secs[i].Entries) != w.n {
			t.Errorf("section %d = %s/%d, want %s/%d", i, secs[i].Kind, len(secs[i].Entries), w.kind, w.n)
		}
	}
	// Bucket/chip sections are alphabetical: no implied exact rank.
	for _, s := range secs {
		if s.Kind != "chips" && s.Kind != "bucket" {
			continue
		}
		names := make([]string, len(s.Entries))
		for i, e := range s.Entries {
			names[i] = e.Name
		}
		if !slices.IsSorted(names) {
			t.Errorf("%s not alphabetical: %v", s.Title, names)
		}
	}
	// Rock Bottom shows true end ranks.
	rock := secs[len(secs)-1]
	for i, e := range rock.Entries {
		if e.Rank != 52+i {
			t.Errorf("rock entry %d rank = %d, want %d", i, e.Rank, 52+i)
		}
	}
}

func TestHomeRendersZonesWithoutScores(t *testing.T) {
	rec := get(t, testHandler(t), "/")
	body := rec.Body.String()
	for _, want := range []string{
		"Top 10", "Knocking on the Door", "The Chasing Pack",
		"The Middle", "Under Pressure", "On the Edge", "Rock Bottom",
		"The five failing states of the week", "Sample edition",
		"New in Top 10", `loading="lazy"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if strings.Contains(strings.ToLower(body), "score") {
		t.Error("home exposes a score")
	}
}
