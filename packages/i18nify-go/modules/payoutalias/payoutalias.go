// Package payoutalias validates payout alias values (the identifiers a payout
// can be sent to in place of a bank account, e.g. Malaysian DuitNow proxies)
// against per-country formats held in the i18nify payout-alias data package.
// The formats are the scheme's rules for outgoing transfers, normalised as the
// scheme does; rules for incoming payments may differ. For KYC identity
// document numbers use the identity_types module.
package payoutalias

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/payout-alias"
)

var (
	// ErrUnsupportedCountry is returned when no alias formats exist for the country.
	ErrUnsupportedCountry = errors.New("payoutalias: unsupported country")
	// ErrUnsupportedType is returned when the country defines no such alias type.
	ErrUnsupportedType = errors.New("payoutalias: unsupported alias type")
	// ErrInvalidAlias is returned when a value breaks the alias type's format.
	ErrInvalidAlias = errors.New("payoutalias: invalid alias value")
)

// Info describes an alias type of a country beyond its value format.
type Info struct {
	// IdentityType is the code of the same document in the identity_types module
	// (e.g. "nric", "passport"), or "" when the alias is not an identity document
	// (e.g. a mobile number).
	IdentityType string
	// RequiresIssuingCountry is true when the scheme also needs the document's
	// issuing country (ISO 3166-1 alpha-3) with the value, as for a passport; for
	// every other alias type the scheme rejects an issuing country.
	RequiresIssuingCountry bool
	// MaxLength is the longest value accepted, in characters as given; 0 means no limit.
	MaxLength int
	// Description is a human-readable summary of the format.
	Description string
}

type format struct {
	re                *regexp.Regexp
	ignoredCharacters string
	trimWhitespace    bool
	info              Info
}

type country struct {
	formats map[string]*format
	types   []string
}

var (
	byCountry map[string]*country
	loadOnce  sync.Once
	loadErr   error
)

func load() (map[string]*country, error) {
	loadOnce.Do(func() {
		src, err := dataSource.GetPayoutAliasData()
		if err != nil {
			loadErr = fmt.Errorf("payoutalias: failed to load payout alias data: %w", err)
			return
		}
		out := make(map[string]*country, len(src.GetCountryAliasRules()))
		for code, rules := range src.GetCountryAliasRules() {
			c := &country{formats: map[string]*format{}}
			for aliasType, f := range rules.GetAliases() {
				re, err := regexp.Compile(f.GetPattern())
				if err != nil {
					loadErr = fmt.Errorf("payoutalias: bad pattern for %s %s: %w", code, aliasType, err)
					return
				}
				c.formats[aliasType] = &format{
					re:                re,
					ignoredCharacters: f.GetIgnoredCharacters(),
					trimWhitespace:    f.GetTrimWhitespace(),
					info: Info{
						IdentityType:           f.GetIdentityType(),
						RequiresIssuingCountry: f.GetRequiresIssuingCountry(),
						MaxLength:              int(f.GetMaxLength()),
						Description:            f.GetDescription(),
					},
				}
				c.types = append(c.types, aliasType)
			}
			sort.Strings(c.types)
			out[strings.ToUpper(code)] = c
		}
		byCountry = out
	})
	return byCountry, loadErr
}

func lookup(countryCode string) (*country, error) {
	all, err := load()
	if err != nil {
		return nil, err
	}
	c, ok := all[strings.ToUpper(countryCode)]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCountry, countryCode)
	}
	return c, nil
}

// SupportedTypes returns the sorted alias type codes a country defines. The
// country code is case-insensitive. It returns ErrUnsupportedCountry for an
// unknown country.
func SupportedTypes(countryCode string) ([]string, error) {
	c, err := lookup(countryCode)
	if err != nil {
		return nil, err
	}
	return append([]string(nil), c.types...), nil
}

// GetInfo returns what the country's data says about an alias type beyond its
// value format: the identity_types code it corresponds to, whether the scheme
// needs an issuing country with it, and its maximum length. The country code is
// case-insensitive; the alias type is case-sensitive. Failures wrap
// ErrUnsupportedCountry or ErrUnsupportedType.
func GetInfo(countryCode, aliasType string) (Info, error) {
	f, err := lookupFormat(countryCode, aliasType)
	if err != nil {
		return Info{}, err
	}
	return f.info, nil
}

func lookupFormat(countryCode, aliasType string) (*format, error) {
	c, err := lookup(countryCode)
	if err != nil {
		return nil, err
	}
	f, ok := c.formats[aliasType]
	if !ok {
		return nil, fmt.Errorf("%w for this country", ErrUnsupportedType)
	}
	return f, nil
}

// ValidateAlias checks an alias value against the country's format for the
// alias type. The country code is case-insensitive; the alias type is
// case-sensitive. The maximum length applies to the value as given; whitespace
// trimming and ignored characters (e.g. NRIC dashes) then follow the country's
// data. An issuing country, when the alias type needs one, is not checked here
// (see GetInfo). Failures wrap ErrUnsupportedCountry,
// ErrUnsupportedType or ErrInvalidAlias; the error text never includes the
// alias value.
func ValidateAlias(countryCode, aliasType, value string) error {
	f, err := lookupFormat(countryCode, aliasType)
	if err != nil {
		return err
	}
	if m := f.info.MaxLength; m > 0 && utf8.RuneCountInString(value) > m {
		return fmt.Errorf("%w: %s", ErrInvalidAlias, f.info.Description)
	}
	if f.trimWhitespace {
		value = strings.TrimSpace(value)
	}
	if f.ignoredCharacters != "" {
		value = strings.Map(func(r rune) rune {
			if strings.ContainsRune(f.ignoredCharacters, r) {
				return -1
			}
			return r
		}, value)
	}
	if !f.re.MatchString(value) {
		return fmt.Errorf("%w: %s", ErrInvalidAlias, f.info.Description)
	}
	return nil
}
