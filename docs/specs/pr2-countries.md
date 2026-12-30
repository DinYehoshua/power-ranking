# PR2 — Country registry (final entity list)

Direction settled by Din 2026-12-29; correctness first, design later.
This PR fixes the entity list the ranking runs on, as data in code
(`countries.go`), with tests pinning every decision. No algorithm, no
database, no UI change.

## The list

- 193 UN member states + Palestine (UN observer) = 194.
- Vatican excluded (the other UN observer).
- Plus six inclusions: Taiwan, Kosovo, Western Sahara, Somaliland,
  Greenland, Puerto Rico.
- **Total: 200 entities.**
- **185 ranked.** 15 micro-entities are **Not Ranked** — the smallest
  by population: Andorra, Antigua and Barbuda, Dominica, Grenada,
  Liechtenstein, Marshall Islands, Micronesia, Monaco, Nauru, Palau,
  Saint Kitts and Nevis, Saint Vincent and the Grenadines, San Marino,
  Tonga, Tuvalu. They stay in the registry (own country pages later)
  and can return by flipping one boolean. Borderline just above the
  line, still ranked: Seychelles, Kiribati, Saint Lucia, Barbados,
  Samoa, Sao Tome and Principe, Vanuatu.
- The ranked set may narrow toward ~130 later based on how the site
  looks and behaves (Din 2026-12-29).

## Codes and flags

- Code = flag asset code, ISO 3166-1 alpha-2 lowercase where assigned.
- Kosovo `xk` and Somaliland `xs` are user-assigned codes (no ISO
  assignment); `xs` follows the jVectorMap/Natural Earth convention.
- Every entity has flag derivatives except **Somaliland**: no source
  SVG/master exists in the 254-flag set. The registry test pins `xs`
  as the single known gap, so adding the asset forces a test update.
  Sourcing/generating the Somaliland flag is follow-up work.

## Acceptance criteria

| # | Criterion | Check |
|---|-----------|-------|
| 1 | Exactly 200 entities, 185 ranked, 15 Not Ranked | `TestCountryRegistryCounts` |
| 2 | Codes and names unique; registry sorted by name | `TestCountryRegistryUniqueAndSorted` |
| 3 | Six inclusions + Palestine present and ranked; Vatican absent | `TestCountryRegistryInclusionsAndExclusion` |
| 4 | Flag asset exists for every entity except the pinned `xs` gap | `TestCountryRegistryFlagAssets` |
| 5 | Sample edition uses only ranked registry entities, names match | `TestSampleEditionUsesRegistry` |
| 6 | `go vet` clean, `go test ./...` pass, CI green | CI |

## Out of scope

Ranking algorithm/methodology, database/editions model, country pages,
Somaliland flag asset, any design change.
