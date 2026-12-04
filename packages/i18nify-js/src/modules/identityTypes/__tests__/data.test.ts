import IDENTITY_TYPES_DATA from '#/i18nify-data/identity_types/data.json';
import { getIdentityTypes, isValidIdentityNumber } from '../index';
import type { IdentityTypesData } from '../types';

const data = (IDENTITY_TYPES_DATA as IdentityTypesData).country_identity_types;
const allTypes = Object.keys(data).flatMap((cc) =>
  data[cc].identity_types.map((type) => ({ cc, type })),
);

describe('identityTypes - data', () => {
  it('covers 243 countries, each with a passport', () => {
    expect(Object.keys(data)).toHaveLength(243);
    Object.keys(data).forEach((cc) => {
      expect(getIdentityTypes(cc).map((type) => type.code)).toContain(
        'passport',
      );
    });
  });

  it('has unique codes and a known holder per country', () => {
    Object.keys(data).forEach((cc) => {
      const codes = data[cc].identity_types.map((type) => type.code);
      expect(new Set(codes).size).toBe(codes.length);
      data[cc].identity_types.forEach((type) => {
        expect(['individual', 'business']).toContain(type.holder);
      });
    });
  });

  it.each(allTypes.filter(({ type }) => type.regex !== null))(
    '$cc/$type.code example matches its regex',
    ({ cc, type }) => {
      expect(type.example).toEqual(expect.any(String));
      expect(
        new RegExp(`^(?:${type.regex})$`).test(type.example as string),
      ).toBe(true);
      expect(isValidIdentityNumber(cc, type.code, type.example as string)).toBe(
        true,
      );
    },
  );
});
