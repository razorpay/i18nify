import * as path from 'path';
import {
  toMetadataAvs,
  COUNTRY_RECONCILIATION,
} from './transformMetadataAvs';

// The real i18nify metadata source (has every code the config references), so
// the build-time guards pass and we assert the full reconciliation end to end.
// eslint-disable-next-line @typescript-eslint/no-var-requires
const realMetadata = require(path.join(
  __dirname,
  '../../../../../i18nify-data/country/metadata/data.json',
));

describe('toMetadataAvs (Razorpay country AVS reconciliation)', () => {
  const result = toMetadataAvs(realMetadata, COUNTRY_RECONCILIATION);
  const info = result.metadata_information;

  test('applies monolith renames the coordinator called out', () => {
    expect(info.CZ).toEqual({ country_name: 'Czech Republic' });
    expect(info.SZ).toEqual({ country_name: 'Swaziland' });
    expect(info.TL).toEqual({ country_name: 'East Timor' });
  });

  test('reproduces quirky monolith strings exactly', () => {
    expect(info.PG).toEqual({ country_name: 'Papua new Guinea' });
    expect(info.BS).toEqual({ country_name: 'Bahamas The' });
    expect(info.MO).toEqual({ country_name: 'Macau S.A.R.' });
    expect(info.CI).toEqual({ country_name: "Cote D'Ivoire (Ivory Coast)" });
  });

  test('passes through names that match (no rename)', () => {
    expect(info.AF).toEqual({ country_name: 'Afghanistan' });
    expect(info.IN).toEqual({ country_name: 'India' });
  });

  test('adds Kosovo (XK), which i18nify metadata lacks', () => {
    expect(realMetadata.metadata_information.XK).toBeUndefined();
    expect(info.XK).toEqual({ country_name: 'Kosovo' });
  });

  test('output is country_name-only for every entry', () => {
    for (const entry of Object.values(info)) {
      expect(Object.keys(entry)).toEqual(['country_name']);
    }
  });

  test('additions are appended after the canonical inventory', () => {
    const codes = Object.keys(info);
    expect(codes[codes.length - 1]).toBe('XK');
    // One more than the canonical count (the XK addition).
    expect(codes.length).toBe(
      Object.keys(realMetadata.metadata_information).length + 1,
    );
  });

  test('config: 69 renames and XK the only addition', () => {
    expect(Object.keys(COUNTRY_RECONCILIATION.renames ?? {})).toHaveLength(69);
    expect(Object.keys(COUNTRY_RECONCILIATION.additions ?? {})).toEqual(['XK']);
  });

  describe('build-time guards', () => {
    test('throws when a rename code is missing from the source metadata', () => {
      const source = {
        metadata_information: { AF: { country_name: 'Afghanistan' } },
      };
      expect(() =>
        toMetadataAvs(source, { renames: { ZZ: 'Zedland' } }),
      ).toThrow(/rename code "ZZ" is not present in i18nify metadata/);
    });

    test('throws when an addition code already exists in the source metadata', () => {
      const source = {
        metadata_information: { XK: { country_name: 'Kosovo (i18nify)' } },
      };
      expect(() =>
        toMetadataAvs(source, { additions: { XK: 'Kosovo' } }),
      ).toThrow(/addition code "XK" already exists in i18nify metadata/);
    });
  });
});
