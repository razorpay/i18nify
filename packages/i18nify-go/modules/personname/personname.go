// Package personname validates person names (beneficiary, contact) against
// per-country rules held in the i18nify person-name data package.
package personname

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/person-name"
)

var (
	// ErrUnsupportedCountry is returned when no name rules exist for the country.
	ErrUnsupportedCountry = errors.New("personname: unsupported country")
	// ErrInvalidName is returned when a name breaks the country's rules.
	ErrInvalidName = errors.New("personname: invalid name")
)

// Rules describes which person names a country accepts.
type Rules struct {
	// AllowedPattern is a regular expression the whole name must match.
	AllowedPattern string
	// MinLength and MaxLength are inclusive, counted in characters of the checked name.
	MinLength int
	MaxLength int
	// Description is a human-readable summary of the rule, suitable for an error message.
	Description string
	// RequireNonWhitespace rejects a name with no non-whitespace character.
	RequireNonWhitespace bool
	// TrimWhitespace removes leading and trailing whitespace before the length and pattern checks.
	TrimWhitespace bool
}

type compiledRules struct {
	Rules
	re *regexp.Regexp
}

var (
	rulesByCountry map[string]*compiledRules
	rulesOnce      sync.Once
	rulesErr       error
)

func loadRules() (map[string]*compiledRules, error) {
	rulesOnce.Do(func() {
		src, err := dataSource.GetPersonNameData()
		if err != nil {
			rulesErr = fmt.Errorf("personname: failed to load person name data: %w", err)
			return
		}
		out := make(map[string]*compiledRules, len(src.GetCountryNameRules()))
		for code, r := range src.GetCountryNameRules() {
			re, err := regexp.Compile(r.GetAllowedPattern())
			if err != nil {
				rulesErr = fmt.Errorf("personname: bad pattern for %s: %w", code, err)
				return
			}
			out[strings.ToUpper(code)] = &compiledRules{
				Rules: Rules{
					AllowedPattern:       r.GetAllowedPattern(),
					MinLength:            int(r.GetMinLength()),
					MaxLength:            int(r.GetMaxLength()),
					Description:          r.GetDescription(),
					RequireNonWhitespace: r.GetRequireNonWhitespace(),
					TrimWhitespace:       r.GetTrimWhitespace(),
				},
				re: re,
			}
		}
		rulesByCountry = out
	})
	return rulesByCountry, rulesErr
}

func lookup(countryCode string) (*compiledRules, error) {
	all, err := loadRules()
	if err != nil {
		return nil, err
	}
	r, ok := all[strings.ToUpper(countryCode)]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCountry, countryCode)
	}
	return r, nil
}

// GetNameRules returns the person-name rules of a country. The country code is
// case-insensitive. It returns ErrUnsupportedCountry when the country has none.
func GetNameRules(countryCode string) (Rules, error) {
	r, err := lookup(countryCode)
	if err != nil {
		return Rules{}, err
	}
	return r.Rules, nil
}

// ValidateName checks a name against the country's rules. When the rules set
// TrimWhitespace, leading and trailing whitespace is removed first; the length
// range is counted in characters. When the rules set RequireNonWhitespace, a
// name with no non-whitespace character is rejected.
// Failures wrap ErrInvalidName (or ErrUnsupportedCountry for an unknown country);
// the error text never includes the name itself.
func ValidateName(countryCode, name string) error {
	r, err := lookup(countryCode)
	if err != nil {
		return err
	}
	if r.TrimWhitespace {
		name = strings.TrimSpace(name)
	}
	if n := utf8.RuneCountInString(name); n < r.MinLength || n > r.MaxLength {
		return fmt.Errorf("%w: %s", ErrInvalidName, r.Description)
	}
	if !r.re.MatchString(name) || (r.RequireNonWhitespace && strings.TrimSpace(name) == "") {
		return fmt.Errorf("%w: %s", ErrInvalidName, r.Description)
	}
	return nil
}
