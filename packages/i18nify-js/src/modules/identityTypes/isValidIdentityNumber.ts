import { withErrorBoundary } from '../../common/errorBoundary';
import { getCompiledRegex, getCountryIdentityTypes } from './data';

/**
 * Checks whether a value is a valid number for an identity type of a country.
 *
 * - Country code and identity type code are trimmed and case-insensitive.
 * - The value is matched exactly as given, with no trimming or case change,
 *   so it is valid only in the form Customer Management Service stores.
 * - When the type has no regex (format not known), any non-empty value is valid.
 * - Unknown country, unknown type or an empty value returns false.
 *
 * @param {string} countryCode - ISO 3166-1 alpha-2 country code (e.g. "MY")
 * @param {string} identityType - Identity type code (e.g. "nric", "passport")
 * @param {string} value - The identity number to check
 * @returns {boolean} true when the value is valid for the type
 *
 * @example
 * isValidIdentityNumber('MY', 'nric', '900101145678'); // true
 * isValidIdentityNumber('SG', 'passport', '12345'); // false
 */
const isValidIdentityNumber = (
  countryCode: string,
  identityType: string,
  value: string,
): boolean => {
  if (typeof identityType !== 'string' || typeof value !== 'string') {
    return false;
  }
  const code = identityType.trim().toLowerCase();
  const match = getCountryIdentityTypes(countryCode).find(
    (type) => type.code === code,
  );
  if (!match) return false;

  if (!value) return false;
  if (!match.regex) return true;

  return getCompiledRegex(match.regex).test(value);
};

export default withErrorBoundary<typeof isValidIdentityNumber>(
  isValidIdentityNumber,
);
