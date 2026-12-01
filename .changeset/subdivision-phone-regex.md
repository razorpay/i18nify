---
"@razorpay/i18nify-js": patch
---

fix(phoneNumber): validate and format GB and BQ subdivision codes (GB-ENG, GB-NIR, GB-SCT, GB-UKM, GB-WLS, BQ-BO, BQ-SA, BQ-SE) with their parent country's phone rules instead of an empty regex that rejected every number
