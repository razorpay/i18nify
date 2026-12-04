// Package identity_types provides the identity document types a person or a
// business can use in a country (e.g. MY NRIC, passport) and validates
// identity numbers against each type's format.
package identity_types

import (
	"fmt"
	"regexp"
	"strings"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/identity_types"
)

// IdentityType mirrors the data layer type for consumer use.
type IdentityType struct {
	Code    string // Lowercase snake_case code, unique within a country (e.g. "nric", "passport").
	Name    string // Display name of the document.
	Holder  string // "individual" or "business".
	Format  string // Human-readable number format; empty when not known.
	Regex   string // Pattern the number must match; empty means no format check.
	Example string // Dummy value that matches Regex; empty when not known.
}

type compiledType struct {
	identityType IdentityType
	pattern      *regexp.Regexp // nil when the type has no regex
}

// store maps country code -> identity type code -> compiled type.
var (
	store     map[string]map[string]compiledType
	typeLists map[string][]IdentityType
)

func init() {
	d, err := dataSource.GetIdentityTypesData()
	if err != nil {
		panic(fmt.Sprintf("failed to load identity types data: %v", err))
	}
	store, typeLists, err = buildStore(d)
	if err != nil {
		panic(fmt.Sprintf("failed to load identity types data: %v", err))
	}
}

func buildStore(d *dataSource.IdentityTypesData) (map[string]map[string]compiledType, map[string][]IdentityType, error) {
	byCode := make(map[string]map[string]compiledType, len(d.GetCountryIdentityTypes()))
	lists := make(map[string][]IdentityType, len(d.GetCountryIdentityTypes()))
	for cc, list := range d.GetCountryIdentityTypes() {
		types := make(map[string]compiledType, len(list.GetIdentityTypes()))
		ordered := make([]IdentityType, 0, len(list.GetIdentityTypes()))
		for _, t := range list.GetIdentityTypes() {
			it := IdentityType{
				Code:    t.GetCode(),
				Name:    t.GetName(),
				Holder:  t.GetHolder(),
				Format:  t.GetFormat(),
				Regex:   t.GetRegex(),
				Example: t.GetExample(),
			}
			var re *regexp.Regexp
			if it.Regex != "" {
				compiled, err := regexp.Compile("^(?:" + it.Regex + ")$")
				if err != nil {
					return nil, nil, fmt.Errorf("invalid regex for %s/%s: %w", cc, it.Code, err)
				}
				re = compiled
			}
			types[it.Code] = compiledType{identityType: it, pattern: re}
			ordered = append(ordered, it)
		}
		byCode[cc] = types
		lists[cc] = ordered
	}
	return byCode, lists, nil
}

// GetIdentityTypes returns the identity types for an ISO 3166-1 alpha-2
// country code (case-insensitive, surrounding spaces ignored). It returns an
// empty slice when the country has no identity types or is unknown.
func GetIdentityTypes(countryCode string) []IdentityType {
	list := typeLists[normaliseCountryCode(countryCode)]
	out := make([]IdentityType, len(list))
	copy(out, list)
	return out
}

// IsValidIdentityNumber reports whether value is a valid number for the given
// identity type code (e.g. "passport") in the given country. It returns false
// when the country or the type is unknown, or when value is empty. When the
// type has no regex (format not known), any non-empty value is valid.
// Surrounding spaces in value are ignored and value is upper-cased before the
// match, so lowercase letters are accepted.
func IsValidIdentityNumber(countryCode, identityType, value string) bool {
	types, ok := store[normaliseCountryCode(countryCode)]
	if !ok {
		return false
	}
	t, ok := types[strings.ToLower(strings.TrimSpace(identityType))]
	if !ok {
		return false
	}
	value = strings.ToUpper(strings.TrimSpace(value))
	if value == "" {
		return false
	}
	if t.pattern == nil {
		return true
	}
	return t.pattern.MatchString(value)
}

func normaliseCountryCode(countryCode string) string {
	return strings.ToUpper(strings.TrimSpace(countryCode))
}
