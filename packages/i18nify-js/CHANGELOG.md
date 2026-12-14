# @razorpay/i18nify-js

## 1.14.0

### Minor Changes

- 35b91cf: feat(geo): add AVS-reconciled subdivisions-avs and metadata-avs data variants for card-network address verification

  Purely additive change. Adds two new generated data variants, reconciled to what Razorpay's AVS submits to the card networks so consumers need zero hardcoded maps:

  - `country/subdivisions-avs/{CC}.json` (states-only `{ country_name, states: { <CODE>: { name } } }`), derived from the full `country/subdivisions/{CC}.json` via a code-keyed config: US drops the military/overseas pseudo-states (Armed Forces AA/AE/AP and FM/MH/PW); MY uses the card-network spellings (6→Malacca, 11→Penang, 4/5/9→Kuala Lumpur/Labuan/Putrajaya); IN uses the `&` forms (AN→"Andaman & Nicobar Islands", JK→"Jammu & Kashmir") and splits the merged UT `DN` into `DN` (Dadra & Nagar Haveli) + `DD` (Daman & Diu).
  - `country/metadata-avs.json` (`{ metadata_information: { <CODE>: { country_name } } }`), a reconciled country list whose names match the Razorpay monolith (69 renames, e.g. Czechia→Czech Republic, Eswatini→Swaziland, Timor-Leste→East Timor) and which adds Kosovo (XK) that i18nify metadata is missing.

  The canonical `country/subdivisions` + `country/metadata` data, `getStates()` and `getAllCountries()` are all unchanged. AVS consumers fetch `country/subdivisions-avs/{CC}.json` and `country/metadata-avs.json` directly.

### Patch Changes

- e263b11: Fix `isValidPhoneNumber` accepting Indian numbers that do not start with 6-9 (for example `1234567890`). The IN regex in `i18nify-data` was the old loose one, and the build regenerates `phoneRegexMapper.json` from that data, so 1.13.0 shipped it. The data now has the strict regex, and a test keeps the mapper and the data the same.

## 1.13.0

### Minor Changes

- 8919e65: Add honorific title metadata to country metadata locales for names utilities.
- 8259eee: Add business entity utilities for categories, sub-categories, and country
  entity types.
- 099ce4b: feat(geo): add configurable address formatting with formatAddressByCountry
- 610e764: Version bump
- 6a9324b: Add identityTypes module: `getIdentityTypes(countryCode)` lists the identity
  document types for a country and `isValidIdentityNumber(countryCode, identityType, value)`
  checks a number against the type's format. Data covers 243 countries
  (Malaysia six types, every other country passport); every type has a format
  regex, with the ICAO Doc 9303 document number field as the passport fallback.
- a3da628: feat(banking): add getBankCode and getBankNameByCode utilities for bidirectional bank name ↔ short code lookup (supported countries: IN, MY, SG, US)

### Patch Changes

- 2d4f07f: feat(dateTime): add country timezone lookup
- c3b70d7: fix: migrate SLL to SLE currency code for Sierra Leone across JS, Go, and data packages
- 887d3fe: Add OIDC permissions to release workflow

## 1.12.7

### Patch Changes

- 13886a6: update regex for DM phone numbers

## 1.12.6

### Patch Changes

- ad1d01a: Feat/get zipcodes by city api
- d464294: feat: add getLocaleList api in geo module
- d8de170: feat: add getDefaultLocaleList api in geo module [ROW-571]
- 2d68274: feat: add getLocaleByCountry api in geo module
- 98d1f5e: feat(geo): add getStatesByZipCode export to geo module [ROW-574]
- 032ea1f: feat(geo): add validateZipCode api in geo module [ROW-575]
- 2589d26: feat: add getCityByZipcode api in geo module [ROW-573]
- 0a7a897: test: add missing UTs in i18nify-js [ROW-771]

## 1.12.5

### Patch Changes

- 7ea622e: fix: update IN phone number regex [ROW-227]

## 1.12.4

### Patch Changes

- 8ce78d5: introduce getDefaultLocaleByCountry api
- 6590a44: feat: Add getListOfBanks api in geo module
- 243859a: update IN,MY country data
- 5bbace7: fix floating point issue in convertToMinorUnit
- 1cd62d0: fix github rawcontent path
- f8fcf09: introduce getByCountry api

## 1.12.3

### Patch Changes

- 934f6b5: fix: add missing dial codes data in i18nify-data

## 1.12.2

### Patch Changes

- b43972e: [chore]: mock changes for triggering release

## 1.12.1

### Patch Changes

- 87faac9: [chore]: mock changes to trigger release
- a10a4a9: playground package set as private to fix changeset release

## 1.11.0

### Minor Changes

- 228ad00: enhance error message clarity and verbosity

## 1.10.3

### Patch Changes

- 948d7fc: fix: fix phone number regex's

## 1.10.2

### Patch Changes

- 89e7ca9: [fix]: fix i18nify currency inconsistency

## 1.10.1

### Patch Changes

- 6959a83: chore: change flags name to lowercase in flags api

## 1.10.0

### Minor Changes

- 08342e6: add new api for masked contact number in phone number module

### Patch Changes

- 3803afe: currency symbol placement evaluation in formatNumberToParts

## 1.9.3

### Patch Changes

- 7321238: feat: refactoring currency module to use central geo data

## 1.9.2

### Patch Changes

- 891908b: Singapore validation bug fixed

## 1.9.1

### Patch Changes

- eb5a756: [fix]: singapore validation regex fixed
- 5083738: fix: text should be treated inValid in isValidPhoneNumber [ATLAS-196]

## 1.9.0

### Minor Changes

- 472f8aa: Feat: Geo-contextual module

### Patch Changes

- 774d07b: Feat: static configs in phone module replaced with i18nify-data
- 3f406fb: Feat: Added an alias of i18nify-data to allow static imports of json within js package
- Feat: Phone number engine modified (dialcode or countryCode treated as mandatory)

## 1.8.1

### Patch Changes

- c7c88c4: [chore]: new currency codes added

## 1.8.0

### Minor Changes

- 33a66ca: Flag service updated to return unpkg url

## 1.7.0

### Minor Changes

- 05e4574: Flags deployed on unpkg

## 1.6.1

### Patch Changes

- 6980dba: fix: update country code data for phone number and currency module

## 1.6.0

### Minor Changes

- 77e9bf7: feat[ATLAS-104]: Introducing Date & Time Module

## 1.5.0

### Minor Changes

- 92bbe13: feat: Add new Geo module - Country Flag SVG's

## 1.4.4

### Patch Changes

- 1d758b7: fix: submodules added in published files in package.json

## 1.4.3

### Patch Changes

- a5b362e: [fix]: sub-module files generated at root and imports fixed for react native

## 1.4.2

### Patch Changes

- c82bd92: [feat]: Add dial codes apis in phoneNumber module

## 1.4.1

### Patch Changes

- 7f8b698: fix: getting empty dialCode in parsePhoneNumber even after getting countryCode

## 1.4.0

### Minor Changes

- 5c6b356: [feat]: shared chunk created for common modules in esm

## 1.3.1

### Patch Changes

- 41852b9: [feat]: add major/minor conversion apis in currency module

## 1.3.0

### Minor Changes

- bb2a1d7: [fix]: generic type from CURRENCIES list removed

## 1.2.0

### Minor Changes

- 8154f6c: Feat: Mono-repo setup added for i18nify and i18nify plugins

## 1.1.0

### Minor Changes

- 61774b3: feat: API contract for formatNumberByParts updated

## 1.3.0

### Minor Changes

- 665a9cc: [feat]: playwright setup added for cross browser testing

### Patch Changes

- 8a6c15b: [fix]: circular dependency fixed

## 1.2.3

### Patch Changes

- 562b692: fix : #36 corrected getLocal function.

## 1.2.2

### Patch Changes

- 45ef401: [fix]:
  - redundant token removed from coverage workflow
  - cjs exports added for sub-modules

## 1.2.1

### Patch Changes

- 3d3c1c8: [feat]: resetState function exposed to consumers

## 1.2.0

### Minor Changes

- b381506: Publish phone number module

## 1.1.0

### Minor Changes

- b0fcee0: [feat]:
  1. Introduced StateManager, getters and setters to handle i18n global state
  2. added support for sub-module import(@razorpay/i18nify-js/currency, @razorpay/i18nify-js/phoneNumber)

## 1.0.3

### Patch Changes

- 1e1b8d8: [fix]: redundant types deleted

## 1.0.2

### Patch Changes

- f1cbf58: public access added at npm publish

## 1.0.1

### Patch Changes

- 26b54ee: Fixing release bugs
