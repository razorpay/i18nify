---
'@razorpay/i18nify-js': minor
---

Add identityTypes module: `getIdentityTypes(countryCode)` lists the identity
document types for a country and `isValidIdentityNumber(countryCode, identityType, value)`
checks a number against the type's format. Data covers 243 countries
(Malaysia six types, every other country passport); every type has a format
regex, with the ICAO Doc 9303 document number field as the passport fallback.
