import {
  toAvsSubdivision,
  AVS_RECONCILIATION,
} from './transformSubdivisionsAvs';

describe('toAvsSubdivision (Razorpay AVS reconciliation, code-keyed)', () => {
  test('no rule: plain states-only projection, key order + nan preserved', () => {
    const full = {
      country_name: 'India',
      states: {
        DL: { name: 'Delhi', cities: { X: {} } },
        XX: { name: 'nan' },
      },
    };
    const result = toAvsSubdivision(full);
    expect(result).toEqual({
      country_name: 'India',
      states: { DL: { name: 'Delhi' }, XX: { name: 'nan' } },
    });
    expect(Object.keys(result.states)).toEqual(['DL', 'XX']);
  });

  test('US: drops the 6 military/overseas codes, keeps real states', () => {
    const full = {
      country_name: 'United States',
      states: {
        CA: { name: 'California' },
        AA: { name: 'Armed Forces Americas' },
        AE: { name: 'Armed Forces Europe' },
        AP: { name: 'Armed Forces Pacific' },
        FM: { name: 'Federated States of Micronesia' },
        MH: { name: 'Marshall Islands' },
        PW: { name: 'Palau' },
        NY: { name: 'New York' },
      },
    };

    const result = toAvsSubdivision(full, AVS_RECONCILIATION.US);

    expect(result.states.CA).toEqual({ name: 'California' });
    expect(result.states.NY).toEqual({ name: 'New York' });
    for (const code of ['AA', 'AE', 'AP', 'FM', 'MH', 'PW']) {
      expect(result.states[code]).toBeUndefined();
    }
    expect(Object.keys(result.states)).toEqual(['CA', 'NY']);
  });

  test('MY: renames the 5 territory/state codes to card-network names', () => {
    const full = {
      country_name: 'Malaysia',
      states: {
        '1': { name: 'Johor' },
        '4': { name: 'Wilayah Persekutuan Kuala Lumpur' },
        '5': { name: 'Wilayah Persekutuan Labuan' },
        '6': { name: 'Melaka' },
        '9': { name: 'Wilayah Persekutuan Putra Jaya' },
        '11': { name: 'Pulau Pinang' },
      },
    };

    const result = toAvsSubdivision(full, AVS_RECONCILIATION.MY);

    expect(result.states['6']).toEqual({ name: 'Malacca' });
    expect(result.states['11']).toEqual({ name: 'Penang' });
    expect(result.states['4']).toEqual({ name: 'Kuala Lumpur' });
    expect(result.states['5']).toEqual({ name: 'Labuan' });
    expect(result.states['9']).toEqual({ name: 'Putrajaya' });
    // Non-reconciled state untouched.
    expect(result.states['1']).toEqual({ name: 'Johor' });
  });

  test('IN: renames AN/JK & splits DN into DN + DD, dropping the merged name', () => {
    const full = {
      country_name: 'India',
      states: {
        DL: { name: 'Delhi' },
        AN: { name: 'Andaman And Nicobar Islands' },
        JK: { name: 'Jammu And Kashmir' },
        DN: { name: 'The Dadra And Nagar Haveli And Daman And Diu' },
        XX: { name: 'nan' },
      },
    };

    const result = toAvsSubdivision(full, AVS_RECONCILIATION.IN);

    expect(result.states.AN).toEqual({ name: 'Andaman & Nicobar Islands' });
    expect(result.states.JK).toEqual({ name: 'Jammu & Kashmir' });
    // Split: DN -> DN (Dadra & Nagar Haveli) + DD (Daman & Diu).
    expect(result.states.DN).toEqual({ name: 'Dadra & Nagar Haveli' });
    expect(result.states.DD).toEqual({ name: 'Daman & Diu' });
    // The merged union-territory name must NOT survive anywhere.
    const names = Object.values(result.states).map((s) => s.name);
    expect(names).not.toContain(
      'The Dadra And Nagar Haveli And Daman And Diu',
    );
    // Passthrough + nan preserved, split expanded in place (DN then DD).
    expect(result.states.DL).toEqual({ name: 'Delhi' });
    expect(result.states.XX).toEqual({ name: 'nan' });
    expect(Object.keys(result.states)).toEqual([
      'DL',
      'AN',
      'JK',
      'DN',
      'DD',
      'XX',
    ]);
  });

  describe('build-time guards', () => {
    test('throws when a declared drop code is missing from the source', () => {
      const full = {
        country_name: 'United States',
        states: { CA: { name: 'California' } },
      };
      // AA/AE/... are declared drops but absent from this source.
      expect(() => toAvsSubdivision(full, AVS_RECONCILIATION.US)).toThrow(
        /drop code "AA" is not present/,
      );
    });

    test('throws when a declared rename code is missing from the source', () => {
      const full = {
        country_name: 'Testland',
        states: { A: { name: 'Alpha' } },
      };
      expect(() =>
        toAvsSubdivision(full, { renames: { ZZ: 'Zeta' } }),
      ).toThrow(/rename code "ZZ" is not present/);
    });

    test('throws when a declared split source code is missing', () => {
      const full = {
        country_name: 'Testland',
        states: { A: { name: 'Alpha' } },
      };
      expect(() =>
        toAvsSubdivision(full, {
          splits: { ZZ: [{ code: 'ZZ', name: 'Z' }] },
        }),
      ).toThrow(/split code "ZZ" is not present/);
    });

    test('throws when a split target would overwrite an existing source code', () => {
      const full = {
        country_name: 'Testland',
        states: { DN: { name: 'Merged' }, DD: { name: 'Already Here' } },
      };
      expect(() =>
        toAvsSubdivision(full, {
          splits: {
            DN: [
              { code: 'DN', name: 'Dadra & Nagar Haveli' },
              { code: 'DD', name: 'Daman & Diu' },
            ],
          },
        }),
      ).toThrow(/split of "DN" would overwrite existing source state "DD"/);
    });

    test('throws on a duplicate output code produced by two splits', () => {
      const full = {
        country_name: 'Testland',
        states: { A: { name: 'Alpha' }, B: { name: 'Beta' } },
      };
      expect(() =>
        toAvsSubdivision(full, {
          splits: {
            A: [{ code: 'X', name: 'Ax' }],
            B: [{ code: 'X', name: 'Bx' }],
          },
        }),
      ).toThrow(/duplicate output state code "X"/);
    });
  });
});
