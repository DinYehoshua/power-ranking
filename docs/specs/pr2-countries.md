# PR2 — Country registry (final entity list)

Direction settled by Din 2026-12-29; correctness first, design later.
This PR fixes the entity list the ranking runs on, as data in code
(`countries.go`), with tests pinning every decision. No algorithm, no
database, no UI change.

## The list

- 193 UN member states + both UN observers (Palestine, Vatican) = 195.
- Plus six inclusions: Taiwan, Kosovo, Western Sahara, Somaliland,
  Greenland, Puerto Rico.
- **Total: 201 entities.**
- **"Excluded" never means deleted** (Din 2026-12-30): an entity that
  is not in the ranking is still in the data, with its own country
  page. The Vatican is in the registry, **Not Ranked**.
- **178 ranked, 23 Not Ranked**: the Vatican plus the 22 smallest
  entities — Andorra, Antigua and Barbuda, Barbados, Dominica,
  Grenada, Kiribati, Liechtenstein, Marshall Islands, Micronesia,
  Monaco, Nauru, Palau, Saint Kitts and Nevis, Saint Lucia, Saint
  Vincent and the Grenadines, Samoa, San Marino, Sao Tome and
  Principe, Seychelles, Tonga, Tuvalu, Vanuatu. (Din moved the last
  seven borderline entities out of the ranking on 2026-12-30.) They
  stay in the registry and can return by flipping one boolean.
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
| 1 | Exactly 201 entities, 178 ranked, 23 Not Ranked | `TestCountryRegistryCounts` |
| 2 | Codes and names unique; registry sorted by name | `TestCountryRegistryUniqueAndSorted` |
| 3 | Six inclusions + Palestine present and ranked; Vatican present, Not Ranked; borderline seven Not Ranked | `TestCountryRegistryInclusionsAndExclusion` |
| 4 | Flag asset exists for every entity except the pinned `xs` gap | `TestCountryRegistryFlagAssets` |
| 5 | Sample edition uses only ranked registry entities, names match | `TestSampleEditionUsesRegistry` |
| 6 | `go vet` clean, `go test ./...` pass, CI green | CI |

## Out of scope

Ranking algorithm/methodology, database/editions model, country pages,
Somaliland flag asset, any design change.
