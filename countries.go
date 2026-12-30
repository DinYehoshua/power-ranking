package main

// Country registry (Din 2026-12-29/30, PR2): the final entity list the
// ranking runs on. 201 entities: the 193 UN member states plus both
// UN observers (Palestine and the Vatican), plus Taiwan, Kosovo,
// Western Sahara, Somaliland, Greenland and Puerto Rico.
//
// "Excluded" never means deleted (Din 2026-12-30): an entity that is
// not in the ranking is still in the data, with its own country page.
// 178 entities are ranked. 23 are Not Ranked — the Vatican plus 22
// micro/small entities
// (Ranked=false): they stay in the registry with their own country
// pages and can return to the ranking later; flipping one boolean
// is the whole change. The ranked set may narrow toward ~130 later
// based on how the site looks and behaves.
//
// Code is the flag asset code (web/static/flags/<code>-<width>.webp),
// ISO 3166-1 alpha-2 lowercase where one exists. Kosovo xk and
// Somaliland xs are user-assigned codes (no ISO assignment); xs is
// the convention used by jVectorMap/Natural Earth. Somaliland's
// flag source (assets/flags/svg/xs.svg) is the public-domain
// Wikimedia Commons SVG (File:Flag of Somaliland.svg, Government
// of Somaliland); it has no weathered master in the private
// archive, so its derivatives are generated per tools/flags/README.
// Until they land, the registry test pins xs as the single known
// flag-asset gap.
type Country struct {
	Code   string
	Name   string
	Ranked bool
}

// Countries is the registry, sorted by name.
var Countries = []Country{
	{Code: "af", Name: "Afghanistan", Ranked: true},
	{Code: "al", Name: "Albania", Ranked: true},
	{Code: "dz", Name: "Algeria", Ranked: true},
	{Code: "ad", Name: "Andorra", Ranked: false},
	{Code: "ao", Name: "Angola", Ranked: true},
	{Code: "ag", Name: "Antigua and Barbuda", Ranked: false},
	{Code: "ar", Name: "Argentina", Ranked: true},
	{Code: "am", Name: "Armenia", Ranked: true},
	{Code: "au", Name: "Australia", Ranked: true},
	{Code: "at", Name: "Austria", Ranked: true},
	{Code: "az", Name: "Azerbaijan", Ranked: true},
	{Code: "bs", Name: "Bahamas", Ranked: true},
	{Code: "bh", Name: "Bahrain", Ranked: true},
	{Code: "bd", Name: "Bangladesh", Ranked: true},
	{Code: "bb", Name: "Barbados", Ranked: false},
	{Code: "by", Name: "Belarus", Ranked: true},
	{Code: "be", Name: "Belgium", Ranked: true},
	{Code: "bz", Name: "Belize", Ranked: true},
	{Code: "bj", Name: "Benin", Ranked: true},
	{Code: "bt", Name: "Bhutan", Ranked: true},
	{Code: "bo", Name: "Bolivia", Ranked: true},
	{Code: "ba", Name: "Bosnia and Herzegovina", Ranked: true},
	{Code: "bw", Name: "Botswana", Ranked: true},
	{Code: "br", Name: "Brazil", Ranked: true},
	{Code: "bn", Name: "Brunei", Ranked: true},
	{Code: "bg", Name: "Bulgaria", Ranked: true},
	{Code: "bf", Name: "Burkina Faso", Ranked: true},
	{Code: "bi", Name: "Burundi", Ranked: true},
	{Code: "cv", Name: "Cabo Verde", Ranked: true},
	{Code: "kh", Name: "Cambodia", Ranked: true},
	{Code: "cm", Name: "Cameroon", Ranked: true},
	{Code: "ca", Name: "Canada", Ranked: true},
	{Code: "cf", Name: "Central African Republic", Ranked: true},
	{Code: "td", Name: "Chad", Ranked: true},
	{Code: "cl", Name: "Chile", Ranked: true},
	{Code: "cn", Name: "China", Ranked: true},
	{Code: "co", Name: "Colombia", Ranked: true},
	{Code: "km", Name: "Comoros", Ranked: true},
	{Code: "cg", Name: "Congo", Ranked: true},
	{Code: "cr", Name: "Costa Rica", Ranked: true},
	{Code: "hr", Name: "Croatia", Ranked: true},
	{Code: "cu", Name: "Cuba", Ranked: true},
	{Code: "cy", Name: "Cyprus", Ranked: true},
	{Code: "cz", Name: "Czechia", Ranked: true},
	{Code: "ci", Name: "Côte d'Ivoire", Ranked: true},
	{Code: "cd", Name: "DR Congo", Ranked: true},
	{Code: "dk", Name: "Denmark", Ranked: true},
	{Code: "dj", Name: "Djibouti", Ranked: true},
	{Code: "dm", Name: "Dominica", Ranked: false},
	{Code: "do", Name: "Dominican Republic", Ranked: true},
	{Code: "ec", Name: "Ecuador", Ranked: true},
	{Code: "eg", Name: "Egypt", Ranked: true},
	{Code: "sv", Name: "El Salvador", Ranked: true},
	{Code: "gq", Name: "Equatorial Guinea", Ranked: true},
	{Code: "er", Name: "Eritrea", Ranked: true},
	{Code: "ee", Name: "Estonia", Ranked: true},
	{Code: "sz", Name: "Eswatini", Ranked: true},
	{Code: "et", Name: "Ethiopia", Ranked: true},
	{Code: "fj", Name: "Fiji", Ranked: true},
	{Code: "fi", Name: "Finland", Ranked: true},
	{Code: "fr", Name: "France", Ranked: true},
	{Code: "ga", Name: "Gabon", Ranked: true},
	{Code: "gm", Name: "Gambia", Ranked: true},
	{Code: "ge", Name: "Georgia", Ranked: true},
	{Code: "de", Name: "Germany", Ranked: true},
	{Code: "gh", Name: "Ghana", Ranked: true},
	{Code: "gr", Name: "Greece", Ranked: true},
	{Code: "gl", Name: "Greenland", Ranked: true},
	{Code: "gd", Name: "Grenada", Ranked: false},
	{Code: "gt", Name: "Guatemala", Ranked: true},
	{Code: "gn", Name: "Guinea", Ranked: true},
	{Code: "gw", Name: "Guinea-Bissau", Ranked: true},
	{Code: "gy", Name: "Guyana", Ranked: true},
	{Code: "ht", Name: "Haiti", Ranked: true},
	{Code: "hn", Name: "Honduras", Ranked: true},
	{Code: "hu", Name: "Hungary", Ranked: true},
	{Code: "is", Name: "Iceland", Ranked: true},
	{Code: "in", Name: "India", Ranked: true},
	{Code: "id", Name: "Indonesia", Ranked: true},
	{Code: "ir", Name: "Iran", Ranked: true},
	{Code: "iq", Name: "Iraq", Ranked: true},
	{Code: "ie", Name: "Ireland", Ranked: true},
	{Code: "il", Name: "Israel", Ranked: true},
	{Code: "it", Name: "Italy", Ranked: true},
	{Code: "jm", Name: "Jamaica", Ranked: true},
	{Code: "jp", Name: "Japan", Ranked: true},
	{Code: "jo", Name: "Jordan", Ranked: true},
	{Code: "kz", Name: "Kazakhstan", Ranked: true},
	{Code: "ke", Name: "Kenya", Ranked: true},
	{Code: "ki", Name: "Kiribati", Ranked: false},
	{Code: "xk", Name: "Kosovo", Ranked: true},
	{Code: "kw", Name: "Kuwait", Ranked: true},
	{Code: "kg", Name: "Kyrgyzstan", Ranked: true},
	{Code: "la", Name: "Laos", Ranked: true},
	{Code: "lv", Name: "Latvia", Ranked: true},
	{Code: "lb", Name: "Lebanon", Ranked: true},
	{Code: "ls", Name: "Lesotho", Ranked: true},
	{Code: "lr", Name: "Liberia", Ranked: true},
	{Code: "ly", Name: "Libya", Ranked: true},
	{Code: "li", Name: "Liechtenstein", Ranked: false},
	{Code: "lt", Name: "Lithuania", Ranked: true},
	{Code: "lu", Name: "Luxembourg", Ranked: true},
	{Code: "mg", Name: "Madagascar", Ranked: true},
	{Code: "mw", Name: "Malawi", Ranked: true},
	{Code: "my", Name: "Malaysia", Ranked: true},
	{Code: "mv", Name: "Maldives", Ranked: true},
	{Code: "ml", Name: "Mali", Ranked: true},
	{Code: "mt", Name: "Malta", Ranked: true},
	{Code: "mh", Name: "Marshall Islands", Ranked: false},
	{Code: "mr", Name: "Mauritania", Ranked: true},
	{Code: "mu", Name: "Mauritius", Ranked: true},
	{Code: "mx", Name: "Mexico", Ranked: true},
	{Code: "fm", Name: "Micronesia", Ranked: false},
	{Code: "md", Name: "Moldova", Ranked: true},
	{Code: "mc", Name: "Monaco", Ranked: false},
	{Code: "mn", Name: "Mongolia", Ranked: true},
	{Code: "me", Name: "Montenegro", Ranked: true},
	{Code: "ma", Name: "Morocco", Ranked: true},
	{Code: "mz", Name: "Mozambique", Ranked: true},
	{Code: "mm", Name: "Myanmar", Ranked: true},
	{Code: "na", Name: "Namibia", Ranked: true},
	{Code: "nr", Name: "Nauru", Ranked: false},
	{Code: "np", Name: "Nepal", Ranked: true},
	{Code: "nl", Name: "Netherlands", Ranked: true},
	{Code: "nz", Name: "New Zealand", Ranked: true},
	{Code: "ni", Name: "Nicaragua", Ranked: true},
	{Code: "ne", Name: "Niger", Ranked: true},
	{Code: "ng", Name: "Nigeria", Ranked: true},
	{Code: "kp", Name: "North Korea", Ranked: true},
	{Code: "mk", Name: "North Macedonia", Ranked: true},
	{Code: "no", Name: "Norway", Ranked: true},
	{Code: "om", Name: "Oman", Ranked: true},
	{Code: "pk", Name: "Pakistan", Ranked: true},
	{Code: "pw", Name: "Palau", Ranked: false},
	{Code: "ps", Name: "Palestine", Ranked: true},
	{Code: "pa", Name: "Panama", Ranked: true},
	{Code: "pg", Name: "Papua New Guinea", Ranked: true},
	{Code: "py", Name: "Paraguay", Ranked: true},
	{Code: "pe", Name: "Peru", Ranked: true},
	{Code: "ph", Name: "Philippines", Ranked: true},
	{Code: "pl", Name: "Poland", Ranked: true},
	{Code: "pt", Name: "Portugal", Ranked: true},
	{Code: "pr", Name: "Puerto Rico", Ranked: true},
	{Code: "qa", Name: "Qatar", Ranked: true},
	{Code: "ro", Name: "Romania", Ranked: true},
	{Code: "ru", Name: "Russia", Ranked: true},
	{Code: "rw", Name: "Rwanda", Ranked: true},
	{Code: "kn", Name: "Saint Kitts and Nevis", Ranked: false},
	{Code: "lc", Name: "Saint Lucia", Ranked: false},
	{Code: "vc", Name: "Saint Vincent and the Grenadines", Ranked: false},
	{Code: "ws", Name: "Samoa", Ranked: false},
	{Code: "sm", Name: "San Marino", Ranked: false},
	{Code: "st", Name: "Sao Tome and Principe", Ranked: false},
	{Code: "sa", Name: "Saudi Arabia", Ranked: true},
	{Code: "sn", Name: "Senegal", Ranked: true},
	{Code: "rs", Name: "Serbia", Ranked: true},
	{Code: "sc", Name: "Seychelles", Ranked: false},
	{Code: "sl", Name: "Sierra Leone", Ranked: true},
	{Code: "sg", Name: "Singapore", Ranked: true},
	{Code: "sk", Name: "Slovakia", Ranked: true},
	{Code: "si", Name: "Slovenia", Ranked: true},
	{Code: "sb", Name: "Solomon Islands", Ranked: true},
	{Code: "so", Name: "Somalia", Ranked: true},
	{Code: "xs", Name: "Somaliland", Ranked: true},
	{Code: "za", Name: "South Africa", Ranked: true},
	{Code: "kr", Name: "South Korea", Ranked: true},
	{Code: "ss", Name: "South Sudan", Ranked: true},
	{Code: "es", Name: "Spain", Ranked: true},
	{Code: "lk", Name: "Sri Lanka", Ranked: true},
	{Code: "sd", Name: "Sudan", Ranked: true},
	{Code: "sr", Name: "Suriname", Ranked: true},
	{Code: "se", Name: "Sweden", Ranked: true},
	{Code: "ch", Name: "Switzerland", Ranked: true},
	{Code: "sy", Name: "Syria", Ranked: true},
	{Code: "tw", Name: "Taiwan", Ranked: true},
	{Code: "tj", Name: "Tajikistan", Ranked: true},
	{Code: "tz", Name: "Tanzania", Ranked: true},
	{Code: "th", Name: "Thailand", Ranked: true},
	{Code: "tl", Name: "Timor-Leste", Ranked: true},
	{Code: "tg", Name: "Togo", Ranked: true},
	{Code: "to", Name: "Tonga", Ranked: false},
	{Code: "tt", Name: "Trinidad and Tobago", Ranked: true},
	{Code: "tn", Name: "Tunisia", Ranked: true},
	{Code: "tm", Name: "Turkmenistan", Ranked: true},
	{Code: "tv", Name: "Tuvalu", Ranked: false},
	{Code: "tr", Name: "Türkiye", Ranked: true},
	{Code: "ug", Name: "Uganda", Ranked: true},
	{Code: "ua", Name: "Ukraine", Ranked: true},
	{Code: "ae", Name: "United Arab Emirates", Ranked: true},
	{Code: "gb", Name: "United Kingdom", Ranked: true},
	{Code: "us", Name: "United States", Ranked: true},
	{Code: "uy", Name: "Uruguay", Ranked: true},
	{Code: "uz", Name: "Uzbekistan", Ranked: true},
	{Code: "vu", Name: "Vanuatu", Ranked: false},
	{Code: "va", Name: "Vatican", Ranked: false},
	{Code: "ve", Name: "Venezuela", Ranked: true},
	{Code: "vn", Name: "Vietnam", Ranked: true},
	{Code: "eh", Name: "Western Sahara", Ranked: true},
	{Code: "ye", Name: "Yemen", Ranked: true},
	{Code: "zm", Name: "Zambia", Ranked: true},
	{Code: "zw", Name: "Zimbabwe", Ranked: true},
}

// CountryByCode looks up a registry entry by flag code.
func CountryByCode(code string) (Country, bool) {
	for _, c := range Countries {
		if c.Code == code {
			return c, true
		}
	}
	return Country{}, false
}

// RankedCountries returns only the entities in the ranking.
func RankedCountries() []Country {
	out := make([]Country, 0, len(Countries))
	for _, c := range Countries {
		if c.Ranked {
			out = append(out, c)
		}
	}
	return out
}
