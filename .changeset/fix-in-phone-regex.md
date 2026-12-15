---
'@razorpay/i18nify-js': patch
---

fix(phoneNumber): restore the IN phone regex that #604 overwrote

#604 changed the IN regex in `i18nify-data/phone-number/country-code-to-phone-number/data.json` to `(?:000800|[2-9]\d\d)\d{7}|1\d{7,12}`, which reverted #218 (ROW-227). The JS `prebuild` regenerates `phoneRegexMapper.json` from that file, so 1.13.0 shipped the loose regex: `isValidPhoneNumber('1234567890', 'IN')` returns `true`, and `isValidPhoneNumber(917394926646, 'IN')` returns `false`. This restores the `[6789]\d{9}` regex with the optional `+91` / `0` prefix.
