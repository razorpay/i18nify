import { getIdentityTypes } from '../index';

describe('identityTypes - getIdentityTypes', () => {
  it('returns all six Malaysia identity types in data order', () => {
    const types = getIdentityTypes('MY');
    expect(types.map((type) => type.code)).toEqual([
      'nric',
      'old_nric',
      'passport',
      'business_registration',
      'army_number',
      'police_number',
    ]);
    expect(types[0]).toEqual({
      code: 'nric',
      name: 'MyKad number (NRIC)',
      holder: 'individual',
      format: '12 digits',
      regex: '^\\d{12}$',
      example: '900101145678',
    });
    expect(
      types.find((type) => type.code === 'business_registration')?.holder,
    ).toBe('business');
  });

  it('returns only passport for a passport-only country', () => {
    const types = getIdentityTypes('SG');
    expect(types).toHaveLength(1);
    expect(types[0]).toEqual(
      expect.objectContaining({
        code: 'passport',
        holder: 'individual',
        example: 'K1234567A',
      }),
    );
  });

  it('returns a regex and an example for every passport', () => {
    const [passport] = getIdentityTypes('AD');
    expect(passport.code).toBe('passport');
    expect(passport.regex).toEqual(expect.any(String));
    expect(passport.example).toEqual(expect.any(String));
  });

  it('matches the country code case-insensitively and trims whitespace', () => {
    expect(getIdentityTypes('my')).toEqual(getIdentityTypes('MY'));
    expect(getIdentityTypes('  sG ')).toEqual(getIdentityTypes('SG'));
  });

  it('returns an empty list for uninhabited territories', () => {
    ['AQ', 'BV', 'GS', 'HM', 'TF', 'UM'].forEach((cc) => {
      expect(getIdentityTypes(cc)).toEqual([]);
    });
  });

  it('returns an empty list for unknown or empty country codes', () => {
    expect(getIdentityTypes('ZZ')).toEqual([]);
    expect(getIdentityTypes('')).toEqual([]);
    expect(getIdentityTypes(undefined as unknown as string)).toEqual([]);
  });

  it('returns copies of the identity type entries', () => {
    const types = getIdentityTypes('MY');
    types[0].code = 'changed';
    expect(getIdentityTypes('MY')[0].code).toBe('nric');
  });
});
