import { withErrorBoundary } from '../../common/errorBoundary';
import { getCountryIdentityTypes } from './data';
import type { IdentityType } from './types';

/**
 * Returns the identity document types for an ISO 3166-1 alpha-2 country code.
 *
 * The country code is trimmed and matched case-insensitively. Returns an empty
 * array when the country has no identity types or is unknown.
 *
 * @param {string} countryCode - ISO 3166-1 alpha-2 country code (e.g. "MY", "sg")
 * @returns {IdentityType[]} Identity types for the country
 *
 * @example
 * getIdentityTypes('MY');
 * // [{ code: 'nric', name: 'MyKad number (NRIC)', holder: 'individual', format: '12 digits', regex: '^\\d{12}$', example: '900101145678' }, ...]
 * getIdentityTypes('AQ'); // []
 */
const getIdentityTypes = (countryCode: string): IdentityType[] =>
  getCountryIdentityTypes(countryCode).map((identityType) => ({
    ...identityType,
  }));

export default withErrorBoundary<typeof getIdentityTypes>(getIdentityTypes);
