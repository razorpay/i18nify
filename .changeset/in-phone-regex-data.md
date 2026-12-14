---
'@razorpay/i18nify-js': patch
---

Fix `isValidPhoneNumber` accepting Indian numbers that do not start with 6-9 (for example `1234567890`). The IN regex in `i18nify-data` was the old loose one, and the build regenerates `phoneRegexMapper.json` from that data, so 1.13.0 shipped it. The data now has the strict regex, and a test keeps the mapper and the data the same.
