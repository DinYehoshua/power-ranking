package main

import "sort"

// Edition is one weekly ranking. PR1 ships a hand-written sample edition so
// the home screen foundation can be reviewed end to end; the AI pipeline,
// database and final country list come later (docs/plan.md). There is
// deliberately no score field anywhere in this model: internal scores are
// never exposed (plan §6.1), and the sample data has none to hide.
type Edition struct {
	Label   string // e.g. "Sample edition"
	Note    string
	Entries []Entry // in exact rank order, rank 1 first
}

// Entry is one country's place in an edition. Rank is exact and stored for
// every entry; the home screen only displays it in the Top 10 and Rock
// Bottom. Bucket sections render alphabetically so no implied rank leaks.
type Entry struct {
	Code     string // flag asset code, e.g. "us"
	Name     string
	Rank     int
	Movement int    // places vs last week; positive = up
	Cue      string // optional transition label, e.g. "New in Top 10"
	Blurb    string // Top 10 / Rock Bottom only
}

// Section is a rendered home-screen zone.
type Section struct {
	Title    string
	Subtitle string
	Kind     string // hero | cards | trio | chips | bucket | edge | rock
	Entries  []Entry
}

// sections splits the edition into the home zones (decisions 2026-12-29):
// exact Top 10 (hero #1, cards 2-7, trio 8-10), Knocking on the Door
// 11-15, The Chasing Pack chips 16-24, growing/shrinking buckets,
// On the Edge 5, and Rock Bottom — the exact bottom five with true
// end ranks.
func (e Edition) sections() []Section {
	n := len(e.Entries)
	alpha := func(entries []Entry) []Entry {
		out := append([]Entry(nil), entries...)
		sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
		return out
	}
	mid := e.Entries[24 : n-10] // between Chasing Pack and On the Edge
	half := len(mid) / 2
	return []Section{
		{Title: "Top 10", Kind: "hero", Entries: e.Entries[0:1]},
		{Kind: "cards", Entries: e.Entries[1:7]},
		{Kind: "trio", Entries: e.Entries[7:10]},
		{Title: "Knocking on the Door", Subtitle: "Five countries a good week away from the Top 10", Kind: "chips", Entries: alpha(e.Entries[10:15])},
		{Title: "The Chasing Pack", Subtitle: "Close behind, in no particular order", Kind: "chips", Entries: alpha(e.Entries[15:24])},
		{Title: "The Middle", Subtitle: "Quiet weeks live here — stability is not failure", Kind: "bucket", Entries: alpha(mid[:half])},
		{Title: "Under Pressure", Subtitle: "Slipping, but not in freefall", Kind: "bucket", Entries: alpha(mid[half:])},
		{Title: "On the Edge", Subtitle: "One bad week from Rock Bottom", Kind: "chips", Entries: alpha(e.Entries[n-10 : n-5])},
		{Title: "Rock Bottom", Subtitle: "The five failing states of the week", Kind: "rock", Entries: e.Entries[n-5:]},
	}
}

// sampleEdition is mock data with a plausible, arguable order — the point
// is to review the screen, not the ranking. 56 entries keep every zone
// populated; this is not the final country list.
func sampleEdition() Edition {
	rows := []Entry{
		{Code: "us", Name: "United States", Movement: 0, Blurb: "Still setting the agenda everyone else reacts to."},
		{Code: "cn", Name: "China", Movement: 1, Blurb: "Trade, tech and Taiwan keep Beijing at the centre of the week."},
		{Code: "in", Name: "India", Movement: -1, Blurb: "Courted by everyone, committing to no one — and growing."},
		{Code: "ua", Name: "Ukraine", Movement: 2, Blurb: "Holding the line keeps Kyiv impossible to ignore."},
		{Code: "gb", Name: "United Kingdom", Movement: 0, Blurb: "Diplomatic reach punching above the economy's weight."},
		{Code: "fr", Name: "France", Movement: -2, Blurb: "Paris wants a seat at every table, and usually gets one."},
		{Code: "de", Name: "Germany", Movement: 1, Blurb: "Europe's engine, restarting after a rough patch."},
		{Code: "jp", Name: "Japan", Movement: 0, Blurb: "Quietly rearming, loudly investing."},
		{Code: "il", Name: "Israel", Movement: 3, Cue: "New in Top 10", Blurb: "Small map, outsized week — as usual."},
		{Code: "br", Name: "Brazil", Movement: -1, Blurb: "South America's heavyweight finds its voice again."},
		// Knocking on the Door (11-15)
		{Code: "tr", Name: "Türkiye", Movement: 2, Cue: "Dropped from Top 10"},
		{Code: "kr", Name: "South Korea", Movement: 1},
		{Code: "sa", Name: "Saudi Arabia", Movement: 0},
		{Code: "pl", Name: "Poland", Movement: 4},
		{Code: "au", Name: "Australia", Movement: -1},
		// The Chasing Pack (16-24)
		{Code: "ca", Name: "Canada", Movement: 0},
		{Code: "mx", Name: "Mexico", Movement: 1},
		{Code: "id", Name: "Indonesia", Movement: 2},
		{Code: "za", Name: "South Africa", Movement: -1},
		{Code: "ng", Name: "Nigeria", Movement: 1},
		{Code: "eg", Name: "Egypt", Movement: 0},
		{Code: "ar", Name: "Argentina", Movement: 3},
		{Code: "es", Name: "Spain", Movement: -2},
		{Code: "it", Name: "Italy", Movement: 0},
		// The Middle (25-35)
		{Code: "nz", Name: "New Zealand", Movement: 0},
		{Code: "se", Name: "Sweden", Movement: 1},
		{Code: "no", Name: "Norway", Movement: 0},
		{Code: "ch", Name: "Switzerland", Movement: -1},
		{Code: "nl", Name: "Netherlands", Movement: 1},
		{Code: "be", Name: "Belgium", Movement: 0},
		{Code: "at", Name: "Austria", Movement: 0},
		{Code: "dk", Name: "Denmark", Movement: 1},
		{Code: "fi", Name: "Finland", Movement: 2},
		{Code: "ie", Name: "Ireland", Movement: 0},
		{Code: "pt", Name: "Portugal", Movement: -1},
		{Code: "gr", Name: "Greece", Movement: 1},
		// Under Pressure (36-46)
		{Code: "hu", Name: "Hungary", Movement: -2},
		{Code: "ro", Name: "Romania", Movement: 0},
		{Code: "bg", Name: "Bulgaria", Movement: -1},
		{Code: "hr", Name: "Croatia", Movement: 1},
		{Code: "sk", Name: "Slovakia", Movement: -1},
		{Code: "lt", Name: "Lithuania", Movement: 2},
		{Code: "lv", Name: "Latvia", Movement: 0},
		{Code: "ee", Name: "Estonia", Movement: 1},
		{Code: "cy", Name: "Cyprus", Movement: 0},
		{Code: "mt", Name: "Malta", Movement: -1},
		// On the Edge (47-51)
		{Code: "pk", Name: "Pakistan", Movement: -3, Cue: "Escaped Rock Bottom"},
		{Code: "mm", Name: "Myanmar", Movement: -1},
		{Code: "ve", Name: "Venezuela", Movement: 0},
		{Code: "lb", Name: "Lebanon", Movement: -2},
		{Code: "iq", Name: "Iraq", Movement: 1},
		// Rock Bottom (52-56)
		{Code: "af", Name: "Afghanistan", Movement: 0, Blurb: "Isolation deepens; ordinary life keeps shrinking."},
		{Code: "so", Name: "Somalia", Movement: -1, Blurb: "A state still fighting to exist on its own territory."},
		{Code: "sy", Name: "Syria", Movement: 2, Blurb: "Rebuilding from rubble, with the world watching cautiously."},
		{Code: "ye", Name: "Yemen", Movement: -2, Blurb: "War, hunger and a coastline nobody can secure."},
		{Code: "sd", Name: "Sudan", Movement: 0, Blurb: "The world's worst displacement crisis, and still falling."},
	}
	for i := range rows {
		rows[i].Rank = i + 1
	}
	return Edition{
		Label:   "Sample edition",
		Note:    "Mock data to review the screen — not a real ranking yet.",
		Entries: rows,
	}
}
