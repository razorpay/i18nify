---
'@razorpay/i18nify-js': minor
---

feat(geo): add AVS-reconciled subdivisions-avs and metadata-avs data variants for card-network address verification

Purely additive change. Adds two new generated data variants, reconciled to what Razorpay's AVS submits to the card networks so consumers need zero hardcoded maps:

- `country/subdivisions-avs/{CC}.json` (states-only `{ country_name, states: { <CODE>: { name } } }`), derived from the full `country/subdivisions/{CC}.json` via a code-keyed config: US drops the military/overseas pseudo-states (Armed Forces AA/AE/AP and FM/MH/PW); MY uses the card-network spellings (6→Malacca, 11→Penang, 4/5/9→Kuala Lumpur/Labuan/Putrajaya); IN uses the `&` forms (AN→"Andaman & Nicobar Islands", JK→"Jammu & Kashmir") and splits the merged UT `DN` into `DN` (Dadra & Nagar Haveli) + `DD` (Daman & Diu).
- `country/metadata-avs.json` (`{ metadata_information: { <CODE>: { country_name } } }`), a reconciled country list whose names match the Razorpay monolith (69 renames, e.g. Czechia→Czech Republic, Eswatini→Swaziland, Timor-Leste→East Timor) and which adds Kosovo (XK) that i18nify metadata is missing.

The canonical `country/subdivisions` + `country/metadata` data, `getStates()` and `getAllCountries()` are all unchanged. AVS consumers fetch `country/subdivisions-avs/{CC}.json` and `country/metadata-avs.json` directly.
