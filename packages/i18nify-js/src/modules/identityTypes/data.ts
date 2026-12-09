import IDENTITY_TYPES_DATA from '#/i18nify-data/identity_types/data.json';
import type { IdentityType, IdentityTypesData } from './types';

const identityTypesData = IDENTITY_TYPES_DATA as IdentityTypesData;

const compiledRegexCache = new Map<string, RegExp>();

/**
 * Returns the identity types stored for a country code, or an empty list.
 * The country code is trimmed and matched case-insensitively.
 */
export const getCountryIdentityTypes = (
  countryCode: unknown,
): IdentityType[] => {
  if (typeof countryCode !== 'string') return [];
  const cc = countryCode.trim().toUpperCase();
  if (!cc) return [];
  return identityTypesData.country_identity_types[cc]?.identity_types ?? [];
};

/**
 * Compiles a data regex into a full-match RegExp, cached by pattern.
 */
export const getCompiledRegex = (regex: string): RegExp => {
  let compiled = compiledRegexCache.get(regex);
  if (!compiled) {
    compiled = new RegExp(`^(?:${regex})$`);
    compiledRegexCache.set(regex, compiled);
  }
  return compiled;
};
