import fs from 'fs';
import path from 'path';

/**
 * Generates the AVS (Address Verification System) reconciled COUNTRY variant at
 * `i18nify-data/country/metadata-avs.json`.
 *
 * Shape (country names only — the dropdown is all checkout's AVS needs):
 *   { "metadata_information": { "<CODE>": { "country_name": "<name>" } } }
 *
 * Why this variant exists
 * -----------------------
 * checkout fetches `country/metadata/data.json` and reads
 * `metadata_information[CODE].country_name` for the country dropdown that feeds
 * AVS. i18nify uses ISO / official country names, whereas the Razorpay api
 * monolith has historically used different common names (and the monolith
 * carries Kosovo, which i18nify metadata is missing). To preserve api parity /
 * prior behaviour without forcing every consumer to ship a country map, this
 * generator emits a reconciled country list that matches the monolith's names.
 *
 * Provenance
 * ----------
 * The reconciliation below was computed by diffing i18nify's
 * `country/metadata/data.json` `country_name` against the Razorpay monolith's
 * country names in `api/resources/json/states_by_country.json` (keyed by
 * `country_code`). For every code whose names differ, the variant takes the
 * MONOLITH's name. Kosovo (XK) has no i18nify metadata entry and is added
 * explicitly. The resolved config is committed in full below so it is reviewable
 * and stable; regenerate + diff (see `check:generated`) guards against drift.
 *
 * NOTE: several monolith names are intentionally quirky / legacy strings
 * ("Papua new Guinea" with a lowercase "new", "Bahamas The", "Gambia The",
 * "Macau S.A.R.", "Hong Kong S.A.R.", "Cote D'Ivoire (Ivory Coast)", etc.).
 * These are reproduced EXACTLY on purpose — they mirror the monolith's legacy
 * strings so AVS parity is preserved. Do not "fix" the casing/spelling here.
 */

// scripts/jsonSubsets/geo -> repo root is five levels up.
const REPO_ROOT = path.resolve(__dirname, '../../../../..');
const SOURCE_FILE = path.join(
  REPO_ROOT,
  'i18nify-data/country/metadata/data.json',
);
const OUTPUT_FILE = path.join(
  REPO_ROOT,
  'i18nify-data/country/metadata-avs.json',
);

type CountryRule = {
  // Source metadata CODE -> reconciled (monolith) country name. Each code MUST
  // exist in i18nify metadata.
  renames?: Record<string, string>;
  // CODE -> country name to ADD. Each code MUST NOT already exist in i18nify
  // metadata (these are countries i18nify is missing, e.g. Kosovo).
  additions?: Record<string, string>;
};

/**
 * Resolved, committed country reconciliation config, keyed by STABLE ISO country
 * CODES. `renames` are the 69 codes where the monolith name differs from
 * i18nify's; `additions` are codes i18nify is missing. See the provenance note
 * above — the quirky monolith strings are intentional for AVS parity.
 */
export const COUNTRY_RECONCILIATION: CountryRule = {
  renames: {
    "AE": "United Arab Emirates",
    "AG": "Antigua And Barbuda",
    "AX": "Aland Islands",
    "BL": "Saint-Barthelemy",
    "BN": "Brunei",
    "BQ": "Bonaire, Sint Eustatius and Saba",
    "BS": "Bahamas The",
    "CC": "Cocos (Keeling) Islands",
    "CD": "Democratic Republic of the Congo",
    "CF": "Central African Republic",
    "CG": "Congo",
    "CI": "Cote D'Ivoire (Ivory Coast)",
    "CK": "Cook Islands",
    "CV": "Cape Verde",
    "CZ": "Czech Republic",
    "DO": "Dominican Republic",
    "FJ": "Fiji Islands",
    "FK": "Falkland Islands",
    "FM": "Micronesia",
    "FO": "Faroe Islands",
    "FR": "France",
    "GB": "United Kingdom",
    "GG": "Guernsey and Alderney",
    "GM": "Gambia The",
    "GS": "South Georgia",
    "HK": "Hong Kong S.A.R.",
    "IM": "Man (Isle of)",
    "IO": "British Indian Ocean Territory",
    "IR": "Iran",
    "KM": "Comoros",
    "KN": "Saint Kitts And Nevis",
    "KP": "North Korea",
    "KR": "South Korea",
    "KY": "Cayman Islands",
    "LA": "Laos",
    "MD": "Moldova",
    "MF": "Saint-Martin (French part)",
    "MH": "Marshall Islands",
    "MK": "Macedonia",
    "MO": "Macau S.A.R.",
    "MP": "Northern Mariana Islands",
    "NE": "Niger",
    "NL": "Netherlands",
    "PG": "Papua new Guinea",
    "PH": "Philippines",
    "PN": "Pitcairn Island",
    "PS": "Palestinian Territory Occupied",
    "RE": "Reunion",
    "RU": "Russia",
    "SD": "Sudan",
    "SH": "Saint Helena",
    "SJ": "Svalbard And Jan Mayen Islands",
    "SY": "Syria",
    "SZ": "Swaziland",
    "TC": "Turks And Caicos Islands",
    "TF": "French Southern Territories",
    "TL": "East Timor",
    "TR": "Turkey",
    "TT": "Trinidad And Tobago",
    "TW": "Taiwan",
    "TZ": "Tanzania",
    "UM": "United States Minor Outlying Islands",
    "US": "United States",
    "VA": "Vatican City State (Holy See)",
    "VC": "Saint Vincent And The Grenadines",
    "VE": "Venezuela",
    "VI": "Virgin Islands (US)",
    "VN": "Vietnam",
    "WF": "Wallis And Futuna Islands",
  },
  additions: {
    // Kosovo has no i18nify metadata entry; the monolith carries it, so AVS
    // needs it in the dropdown.
    "XK": "Kosovo",
  },
};

type MetadataAvs = {
  metadata_information: Record<string, { country_name: string }>;
};

/**
 * Projects the full i18nify country metadata down to a `{ country_name }`-only
 * map and applies the AVS country reconciliation. Exported so tests can assert
 * the transform in isolation.
 *
 * Build-time safety (same philosophy as the subdivisions-avs reconciliation):
 * - every `renames` code MUST exist in the source metadata, else THROW (so a
 *   code that drifts out of i18nify breaks the build, not payments);
 * - every `additions` code MUST NOT already exist in the source metadata, else
 *   THROW (an addition that i18nify has since added must be promoted to a
 *   rename deliberately rather than silently shadowing the canonical entry).
 */
export const toMetadataAvs = (
  source: {
    metadata_information?: Record<string, { country_name: string }>;
  },
  rule: CountryRule = {},
): MetadataAvs => {
  const metadata = source.metadata_information || {};
  const renames = rule.renames ?? {};
  const additions = rule.additions ?? {};

  for (const code of Object.keys(renames)) {
    if (!Object.prototype.hasOwnProperty.call(metadata, code)) {
      throw new Error(
        `Country AVS reconciliation: rename code "${code}" is not present in i18nify metadata — the reconciliation config has drifted from the data.`,
      );
    }
  }
  for (const code of Object.keys(additions)) {
    if (Object.prototype.hasOwnProperty.call(metadata, code)) {
      throw new Error(
        `Country AVS reconciliation: addition code "${code}" already exists in i18nify metadata — promote it to a rename instead of adding it.`,
      );
    }
  }

  const out: Record<string, { country_name: string }> = {};
  // Canonical codes in source order, with the monolith name where it differs.
  for (const code of Object.keys(metadata)) {
    out[code] = {
      country_name: Object.prototype.hasOwnProperty.call(renames, code)
        ? renames[code]
        : metadata[code].country_name,
    };
  }
  // Explicit additions appended after the canonical inventory.
  for (const code of Object.keys(additions)) {
    out[code] = { country_name: additions[code] };
  }

  return { metadata_information: out };
};

export default async () => {
  const source = JSON.parse(fs.readFileSync(SOURCE_FILE, 'utf8'));
  const avs = toMetadataAvs(source, COUNTRY_RECONCILIATION);

  if (fs.existsSync(OUTPUT_FILE)) {
    await fs.promises.unlink(OUTPUT_FILE);
  }

  await fs.promises.writeFile(
    OUTPUT_FILE,
    `${JSON.stringify(avs, null, 2)}\n`,
    'utf8',
  );

  const count = Object.keys(avs.metadata_information).length;
  console.log(`metadata-avs: ${count} country name(s) written successfully.`);
};
