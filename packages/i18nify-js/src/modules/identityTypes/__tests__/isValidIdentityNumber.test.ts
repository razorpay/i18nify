import { isValidIdentityNumber } from '../index';

describe('identityTypes - isValidIdentityNumber', () => {
  describe('Malaysia', () => {
    it.each([
      ['nric', '900101145678', true],
      ['nric', '90010114567', false],
      ['nric', '900101-14-5678', false],
      ['old_nric', 'A1234567', true],
      ['old_nric', 'a1234567', true],
      ['old_nric', '12345678', false],
      ['passport', 'A12345678', true],
      ['passport', 'A1234567890123456789', false],
      ['passport', 'A1234-567', false],
      ['business_registration', '201901012345', true],
      ['business_registration', 'SSM-12345', false],
      ['army_number', '123456', true],
      ['army_number', 'T123456', false],
      ['police_number', 'RF/123456', true],
      ['police_number', 'RF-123456', false],
    ])('%s "%s" -> %s', (identityType, value, expected) => {
      expect(isValidIdentityNumber('MY', identityType, value)).toBe(expected);
    });
  });

  describe('passport with a regex', () => {
    it('validates Singapore passports', () => {
      expect(isValidIdentityNumber('SG', 'passport', 'K1234567A')).toBe(true);
      expect(isValidIdentityNumber('SG', 'passport', ' K1234567A ')).toBe(
        false,
      );
      expect(isValidIdentityNumber('SG', 'passport', '12345')).toBe(false);
      expect(isValidIdentityNumber('SG', 'passport', 'k1234567a')).toBe(false);
    });

    it('validates India and US passports', () => {
      expect(isValidIdentityNumber('IN', 'passport', 'J1234567')).toBe(true);
      expect(isValidIdentityNumber('IN', 'passport', 'J12345678')).toBe(false);
      expect(isValidIdentityNumber('US', 'passport', 'A12345678')).toBe(true);
      expect(isValidIdentityNumber('US', 'passport', '123456789')).toBe(true);
      expect(isValidIdentityNumber('US', 'passport', 'AB1234567')).toBe(false);
    });
  });

  describe('passport with the ICAO fallback regex', () => {
    it('accepts 1 to 9 uppercase letters or digits only', () => {
      expect(isValidIdentityNumber('EH', 'passport', 'A1234567')).toBe(true);
      expect(isValidIdentityNumber('EH', 'passport', 'anything-123')).toBe(
        false,
      );
      expect(isValidIdentityNumber('EH', 'passport', 'A12345678X')).toBe(false);
      expect(isValidIdentityNumber('EH', 'passport', '')).toBe(false);
    });
  });

  it('returns false for unknown countries, territories and types', () => {
    expect(isValidIdentityNumber('ZZ', 'passport', 'K1234567A')).toBe(false);
    expect(isValidIdentityNumber('AQ', 'passport', 'K1234567A')).toBe(false);
    expect(isValidIdentityNumber('', 'passport', 'K1234567A')).toBe(false);
    expect(isValidIdentityNumber('SG', 'nric', 'S1234567D')).toBe(false);
    expect(isValidIdentityNumber('MY', '', '900101145678')).toBe(false);
  });

  it('matches country and type codes case-insensitively', () => {
    expect(isValidIdentityNumber('my', 'nric', '900101145678')).toBe(true);
    expect(isValidIdentityNumber('sg', 'passport', 'K1234567A')).toBe(true);
    expect(isValidIdentityNumber('MY', 'NRIC', '900101145678')).toBe(true);
  });

  it('returns false for empty or non-string values', () => {
    expect(isValidIdentityNumber('MY', 'nric', '')).toBe(false);
    expect(
      isValidIdentityNumber('MY', 'nric', 900101145678 as unknown as string),
    ).toBe(false);
  });
});
