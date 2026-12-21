# i18nify-go

A comprehensive internationalization solution for Go applications, providing easy access to country, currency, phone number, bank codes, and subdivision data.

## Requirements
- Go 1.20 or higher

## Installation

```bash
go get github.com/razorpay/i18nify/packages/i18nify-go
```

## How Data Is Loaded

This package uses an **externalized data architecture**. All data lives in dedicated Go modules under [`i18nify-data/go/`](../../i18nify-data/go/) in this repository, separate from the consumer code.

```
i18nify-data/go/
├── bankcodes/                          # Bank codes data package
│   └── network-codes/                  # Payment network bank ids (e.g. MY PayNet) data package
├── currency/                           # Currency data package
├── country/
│   ├── metadata/                       # Country metadata data package
│   └── subdivisions/                   # Country subdivisions data package
├── payout-alias/                       # Payout alias (e.g. DuitNow proxy) formats data package
├── person-name/                        # Person name rules data package
└── phone-number/
    └── country-code-to-phone-number/   # Phone number data package
```

### How it works

Each data package:
1. Contains a **proto-generated Go struct** (`*.pb.go`) defining the data schema
2. Embeds the source JSON data via `//go:embed data/*.json`
3. Exposes a **`Get*Data()` function** that deserializes the JSON into the proto struct once (lazy, cached)

The consumer modules (`packages/i18nify-go/modules/`) import these data packages and call the getter functions. They then convert the proto types into their own exported types via a `convertFromDataSource()` function.

```
Source JSON (i18nify-data/*)
    ↓  copied by generate-package.sh
Embedded JSON (i18nify-data/go/*/data/*.json)
    ↓  protojson.Unmarshal (once, cached)
Proto struct (*pb.go)
    ↓  convertFromDataSource()
Consumer struct (returned to callers)
```

### Data lifecycle

- Data is loaded **once** on first call via `sync.Once` (single file) or an RWMutex cache keyed by country code (multi-file)
- All subsequent calls return from the in-memory cache
- The Go binary embeds all data at compile time — no network calls, no file I/O at runtime

### Updating data

Data is updated automatically by the **Auto-Generate Go Packages** CI workflow whenever source data changes in `i18nify-data/`. The workflow:
1. Validates the source data against the proto schema
2. Regenerates the data package (copies JSON, recompiles proto)
3. Commits the updated package and bumps the version in `go.mod`

---

## Features

### 1. Country Metadata
- Country names and codes (ISO 3166-1 alpha-2 and alpha-3)
- Supported currencies and default currency
- International dial codes
- Timezone information with UTC offsets
- Default locale settings
- Locale list

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/country_metadata"

info := country_metadata.GetMetadataInformation("IN")
fmt.Println(info.CountryName)       // India
fmt.Println(info.DialCode)          // +91
fmt.Println(info.SupportedCurrency) // [INR]
fmt.Println(info.Alpha3)            // IND

// Lookup by numeric code
info = country_metadata.GetMetadataInformationByISONumericCode("356") // India

// Lookup by alpha-3
code := country_metadata.GetCountryCodeFromAlpha3("IND") // IN

// Lookup by country name
code = country_metadata.GetCountryCodeISO2("India") // IN
```

### 2. Currency
- Currency names, symbols, and ISO 4217 numeric codes
- Minor unit (decimal places)
- Physical currency denominations
- Conversion between major and minor units

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/currency"

info, _ := currency.GetCurrencyInformation("INR")
fmt.Println(info.Name)    // Indian Rupee
fmt.Println(info.Symbol)  // ₹
fmt.Println(info.NumericCode) // 356

sym, _ := currency.GetCurrencySymbol("USD")  // $

code, _ := currency.GetCurrencyCodeByISONumericCode("840") // USD

// Format amounts
formatted, _ := info.FormatCurrency(1500000, "en-IN") // 15,00,000.00

// Exact major <-> minor conversion on strings (no float64)
sen, _ := currency.ConvertToMinorUnitString("MYR", "1234.5")    // "123450"
_, err := currency.ConvertToMinorUnitString("MYR", "1.005")     // errors.Is(err, currency.ErrAmountTooPrecise)
rm, _ := currency.ConvertToMajorUnitString("MYR", "123450")     // "1234.50"
```

### 3. Phone Numbers
- International dial codes
- Country-specific phone number format patterns
- Regex for validation

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/phonenumber"

info := phonenumber.GetCountryTeleInformation("IN")
fmt.Println(info.DialCode) // +91
fmt.Println(info.Format)   // xxxx xxxxxx
fmt.Println(info.Regex)    // (?:000800|[2-9]\d\d)\d{7}|1\d{7,12}
```

### 3a. Person Names
- Per-country allowed characters and length range, optionally on the trimmed name (currently MY, matching what CFA accepts for a beneficiary name)

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/personname"

err := personname.ValidateName("MY", "Muthu a/l Rajan") // nil
err = personname.ValidateName("MY", "Tan, Mei Ling")    // nil
err = personname.ValidateName("MY", " Al ")             // errors.Is(err, personname.ErrInvalidName): 2 characters once trimmed
rules, _ := personname.GetNameRules("MY")               // 3-120 characters, trimmed
```

### 3b. Payout Aliases
- Per-country formats of the aliases a payout can be sent to in place of a bank account, as the scheme accepts them for outgoing transfers (currently MY DuitNow proxies: MBNO, NRIC, PSPT, BREG, ARMN). Rules for incoming payments may differ
- `GetInfo` gives each alias type's `identity_types` code, whether the scheme also needs the document's issuing country (PSPT), and its maximum length
- For KYC identity document numbers, use Identity Types (section 6)

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/payoutalias"

err := payoutalias.ValidateAlias("MY", "NRIC", "880101-01-5555") // nil (dashes and spaces are ignored, as DuitNow does)
err = payoutalias.ValidateAlias("MY", "NRIC", "123")             // errors.Is(err, payoutalias.ErrInvalidAlias)
err = payoutalias.ValidateAlias("MY", "MBNO", "+60 12-345 6789") // errors.Is(err, payoutalias.ErrInvalidAlias): only spaces are ignored for MBNO
types, _ := payoutalias.SupportedTypes("MY")                     // [ARMN BREG MBNO NRIC PSPT]
info, _ := payoutalias.GetInfo("MY", "PSPT")                      // {IdentityType: passport, RequiresIssuingCountry: true, MaxLength: 255}
```

### 4. Country Subdivisions
- State/province names and codes
- City information with timezones and district names
- Postal/ZIP code data
- City-to-ZIP code mapping
- Available country codes

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/country_subdivisions"

data := country_subdivisions.GetCountrySubdivisions("IN")
fmt.Println(data.CountryName) // India

state, _ := data.GetStateByStateCode("KA")
fmt.Println(state.GetName())         // Karnataka
fmt.Println(len(state.GetCities()))  // 30

// List all available country codes
codes, _ := country_subdivisions.GetAvailableCountryCodes() // [IN MY SG US]
```

**Supported countries:** IN (India), MY (Malaysia), SG (Singapore), US (United States)

### 5. Bank Codes
- SWIFT / BIC code validation
- Routing number validation (US)
- IFSC code validation (India)
- Bank name lookup by short code or identifier
- Full bank list per country

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/bankcodes"

// Validate an identifier
valid, _ := bankcodes.IsValidBankIdentifier("IN", "IFSC", "ABHY0065001") // true
valid, _ = bankcodes.IsValidBankIdentifier("US", "ROUTING_NUMBER", "053208066") // true

// Lookup by short code
name, _ := bankcodes.GetBankNameFromShortCode("US", "USBK")  // U.S. BANK N.A.
ids, _  := bankcodes.GetDefaultBankIdentifiersFromShortCode("US", "BUYE")

// All banks for a country
banks, _ := bankcodes.GetAllBanksWithShortCodes("IN") // map[shortCode]bankName
```

**Supported countries:** IN (India), MY (Malaysia), SG (Singapore), US (United States)

### 5a. Bank Network Codes
- Maps the bank ids a payment network uses to Razorpay's bank code and segment (retail / corporate)
- Currently MY PayNet: the FPX / Direct Debit (FPX recurring) buyer bank ids, as FPX messages and bank files name the payer's bank

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/banknetworkcodes"

bank, _ := banknetworkcodes.Lookup("MY", banknetworkcodes.NetworkPayNet, "MBB0228") // {Code: MBBE, Segment: retail}
bank, _ = banknetworkcodes.Lookup("MY", "paynet", "PBB0234")                       // {Code: PBBN_C, Segment: corporate}
_, err := banknetworkcodes.Lookup("MY", "paynet", "XYZ0001")                       // errors.Is(err, banknetworkcodes.ErrUnknownBank)
ids, _ := banknetworkcodes.NetworkBankIDs("MY", "paynet")                          // sorted PayNet bank ids
```

### 6. Identity Types
- Identity document types per country (code, name, holder, format, regex, example)
- Identity number validation against the type's regex

```go
import "github.com/razorpay/i18nify/packages/i18nify-go/modules/identity_types"

types := identity_types.GetIdentityTypes("MY") // nric, old_nric, passport, business_registration, army_number, police_number
fmt.Println(types[0].Code, types[0].Holder)     // nric individual

identity_types.IsValidIdentityNumber("MY", "nric", "900101145678") // true
identity_types.IsValidIdentityNumber("SG", "passport", "K1234567A") // true
identity_types.IsValidIdentityNumber("SG", "passport", "12345")     // false
identity_types.GetIdentityTypes("AQ")                               // [] (no identity types)
```

Country and type codes are case-insensitive; the value is matched exactly as given, with no trimming or case change. Every type has a regex. Unknown country, unknown type, an empty value or a value that does not match the regex returns false.

**Supported countries:** 243 countries. MY has six types; every other country has `passport` only. AQ, BV, GS, HM, TF and UM have no identity types.

---

## Package Structure

```
packages/i18nify-go/
├── modules/
│   ├── bankcodes/            # Bank code validation and information
│   ├── currency/             # Currency information and formatting
│   ├── payoutalias/          # Payout alias formats per country
│   ├── personname/           # Person name validation rules per country
│   ├── phonenumber/          # Phone number formats and dial codes
│   ├── country_metadata/     # Country metadata (dial code, flag, locale, etc.)
│   ├── identity_types/       # Identity document types and number validation
│   └── country_subdivisions/ # States, cities, and postal codes
└── example/
    └── example.go            # Usage examples

i18nify-data/go/              # Externalized data packages (auto-generated)
├── bankcodes/
├── currency/
├── identity_types/
├── country/
│   ├── metadata/
│   └── subdivisions/
├── payout-alias/
├── person-name/
└── phone-number/
    └── country-code-to-phone-number/
```

## Data Sources

| Module | Countries | Source |
|---|---|---|
| Subdivisions | IN | [All India Pincode Directory](https://www.data.gov.in/catalog/all-india-pincode-directory) |
| Subdivisions | MY | [Malaysia Postcode](https://malaysiapostcode.com/) |
| Subdivisions | US | [United States ZIP Codes](https://www.unitedstateszipcodes.org) |
| Subdivisions | SG | Singapore postal data |
| Currency | All | ISO 4217 |
| Country Metadata | 249 countries | ISO 3166-1 |
| Bank Codes | IN, MY, SG, US | Country-specific banking registries |
| Phone Numbers | 260 countries | ITU-T E.164 |
| Payout Aliases | MY | DuitNow proxy formats: NRIC, passport, army and business registration numbers |
| Person Names | MY | Malaysia bulk-upload beneficiary name rule |
| Identity Types | 243 countries | Issuing-government sites, ICAO Doc 9303, bank KYC lists |

## Contributing

- Open issues for bugs or feature requests
- Submit pull requests with improvements
- To add a new country to subdivisions or bankcodes, add the source data under `i18nify-data/` — the CI pipeline auto-generates the Go package

## License
[License details to be added]
