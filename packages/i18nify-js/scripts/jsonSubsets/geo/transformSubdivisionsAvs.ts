import fs from 'fs';
import path from 'path';

/**
 * Generates the AVS (Address Verification System) reconciled subdivisions
 * variant at `i18nify-data/country/subdivisions-avs/{CC}.json`.
 *
 * Shape (states-only, same as the canonical subdivisions but without the nested
 * cities/zipcodes):
 *   {
 *     "country_name": "India",
 *     "states": { "DL": { "name": "Delhi" }, ... }
 *   }
 *
 * Why this variant exists
 * -----------------------
 * The canonical `country/subdivisions/{CC}.json` keeps ISO / i18nify state names
 * and is consumed unchanged by getStates/getCities/getZipcodes. The card
 * networks (Visa / Mastercard), however, expect certain legacy / spelled-out
 * state names and do NOT recognise a handful of US military / overseas "states".
 * When Razorpay's AVS submits a mismatched state during authorization the
 * network returns an avs_result mismatch and the payment can be declined.
 *
 * This generator centralises that reconciliation in i18nify so the AVS consumers
 * (checkout / fcb / static) fetch `country/subdivisions-avs/{CC}.json` directly
 * and need ZERO hardcoded maps. The reconciliation rules below encode Razorpay's
 * payment / card-network AVS submission mapping and are applied to the FULL
 * `subdivisions/{CC}.json` source so the AVS names never drift from the
 * canonical state inventory.
 *
 * Determinism: source key order is preserved (a split expands in place), nan /
 * empty entries are preserved except where a rule changes them, and files are
 * written with 2-space indentation and a trailing newline to match the sibling
 * data trees.
 */

// scripts/jsonSubsets/geo -> repo root is five levels up.
const REPO_ROOT = path.resolve(__dirname, '../../../../..');
const SOURCE_DIR = path.join(REPO_ROOT, 'i18nify-data/country/subdivisions');
const AVS_OUTPUT_DIR = path.join(
  REPO_ROOT,
  'i18nify-data/country/subdivisions-avs',
);

type SlimState = { name: string };
type SlimSubdivision = {
  country_name: string;
  states: Record<string, SlimState>;
};

type AvsSplitEntry = { code: string; name: string };
type AvsRule = {
  // Source state CODES to drop entirely.
  drops?: string[];
  // Source state CODE -> reconciled AVS name; the code itself is preserved.
  renames?: Record<string, string>;
  // Source state CODE -> ordered replacement entries emitted in its place.
  splits?: Record<string, AvsSplitEntry[]>;
};

/**
 * Per-country Razorpay AVS reconciliation config, keyed by STABLE ISO state
 * CODES (not display names) so a canonical name edit upstream cannot silently
 * detach a rule. Countries absent from this map are emitted as a plain
 * states-only projection (canonical names, no changes).
 */
export const AVS_RECONCILIATION: Record<string, AvsRule> = {
  US: {
    // AA/AE/AP are military postal regions; FM/MH/PW are separate sovereign
    // nations that share the US subdivisions file — none are US states for AVS.
    drops: ['AA', 'AE', 'AP', 'FM', 'MH', 'PW'],
  },
  MY: {
    // Card networks expect the legacy / short English spellings.
    // 6=Melaka, 11=Pulau Pinang, 4/5/9 = the federal territories.
    renames: {
      '6': 'Malacca',
      '11': 'Penang',
      '4': 'Kuala Lumpur',
      '5': 'Labuan',
      '9': 'Putrajaya',
    },
  },
  IN: {
    // "And" -> "&" forms the networks submit.
    renames: {
      AN: 'Andaman & Nicobar Islands',
      JK: 'Jammu & Kashmir',
    },
    // The merged UT (source "DN") is still treated as the two historical UTs by
    // the networks: DN (Dadra & Nagar Haveli) + DD (Daman & Diu).
    splits: {
      DN: [
        { code: 'DN', name: 'Dadra & Nagar Haveli' },
        { code: 'DD', name: 'Daman & Diu' },
      ],
    },
  },
};

/**
 * Projects a full subdivision document down to its states-only shape and applies
 * the per-country AVS reconciliation rule. Exported so tests can assert the
 * transform in isolation.
 *
 * Build-time safety: every declared drop/rename/split code MUST exist in the
 * source states, otherwise this THROWS — so upstream data drift breaks the build
 * instead of silently shipping a stale AVS mapping into the payments path. A
 * split whose target code would collide with an existing source code (or with
 * another already-written code) also THROWS instead of silently overwriting.
 */
export const toAvsSubdivision = (
  full: {
    country_name: string;
    states?: Record<string, { name: string }>;
  },
  rule: AvsRule = {},
): SlimSubdivision => {
  const states = full.states || {};
  const drops = new Set(rule.drops ?? []);
  const renames = rule.renames ?? {};
  const splits = rule.splits ?? {};
  const country = full.country_name;

  const assertCodeExists = (code: string, kind: string) => {
    if (!Object.prototype.hasOwnProperty.call(states, code)) {
      throw new Error(
        `AVS reconciliation (${country}): ${kind} code "${code}" is not present in the source states — the reconciliation config has drifted from the data.`,
      );
    }
  };

  // 1) Every declared rule code must map to a real source state.
  for (const code of drops) assertCodeExists(code, 'drop');
  for (const code of Object.keys(renames)) assertCodeExists(code, 'rename');
  for (const code of Object.keys(splits)) {
    assertCodeExists(code, 'split');
    // 2) Split collision guard against the SOURCE: a target code (other than the
    //    split source itself, which is being replaced) must not already exist.
    for (const entry of splits[code]) {
      if (
        entry.code !== code &&
        Object.prototype.hasOwnProperty.call(states, entry.code)
      ) {
        throw new Error(
          `AVS reconciliation (${country}): split of "${code}" would overwrite existing source state "${entry.code}".`,
        );
      }
    }
  }

  const avsStates: Record<string, SlimState> = {};
  // 3) Collision guard against already-written output.
  const write = (code: string, name: string) => {
    if (Object.prototype.hasOwnProperty.call(avsStates, code)) {
      throw new Error(
        `AVS reconciliation (${country}): duplicate output state code "${code}".`,
      );
    }
    avsStates[code] = { name };
  };

  for (const stateCode of Object.keys(states)) {
    // Split replaces the source entry in place with its ordered expansion.
    if (Object.prototype.hasOwnProperty.call(splits, stateCode)) {
      for (const entry of splits[stateCode]) write(entry.code, entry.name);
      continue;
    }

    if (drops.has(stateCode)) {
      continue;
    }

    write(
      stateCode,
      Object.prototype.hasOwnProperty.call(renames, stateCode)
        ? renames[stateCode]
        : states[stateCode].name,
    );
  }

  return {
    country_name: country,
    states: avsStates,
  };
};

export default async () => {
  const entries = fs
    .readdirSync(SOURCE_DIR)
    .filter((entry) => entry.endsWith('.json') && entry !== 'schema.json')
    .sort();

  await fs.promises.mkdir(AVS_OUTPUT_DIR, { recursive: true });

  for (const fileName of entries) {
    const sourcePath = path.join(SOURCE_DIR, fileName);
    const outputPath = path.join(AVS_OUTPUT_DIR, fileName);
    const countryCode = path.basename(fileName, '.json');

    const full = JSON.parse(fs.readFileSync(sourcePath, 'utf8'));
    const avs = toAvsSubdivision(full, AVS_RECONCILIATION[countryCode]);

    if (fs.existsSync(outputPath)) {
      await fs.promises.unlink(outputPath);
    }

    await fs.promises.writeFile(
      outputPath,
      `${JSON.stringify(avs, null, 2)}\n`,
      'utf8',
    );
  }

  console.log(
    `subdivisions-avs: ${entries.length} country file(s) created successfully.`,
  );
};
