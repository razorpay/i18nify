// Who holds the identity document.
export type IdentityHolderType = 'individual' | 'business';

// One identity document a person or a business can use in a country
// (e.g. MY "nric", "passport").
export interface IdentityType {
  code: string; // Lowercase snake_case code, unique within a country
  name: string; // Display name of the document
  holder: IdentityHolderType;
  format: string; // Human-readable number format
  regex: string; // Pattern the number must match; every type has one
  example: string; // Dummy value that matches regex
}

// Raw shape of i18nify-data/identity_types/data.json.
export interface IdentityTypesData {
  country_identity_types: Record<string, { identity_types: IdentityType[] }>;
}
