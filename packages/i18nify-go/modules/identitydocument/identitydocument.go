// Package identitydocument validates national identity document numbers
// (e.g. Malaysian NRIC) against per-country formats held in the i18nify
// identity-document data package.
package identitydocument

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/identity-document"
)

var (
	// ErrUnsupportedCountry is returned when no document formats exist for the country.
	ErrUnsupportedCountry = errors.New("identitydocument: unsupported country")
	// ErrUnsupportedType is returned when the country defines no such document type.
	ErrUnsupportedType = errors.New("identitydocument: unsupported document type")
	// ErrInvalidDocument is returned when a value breaks the document type's format.
	ErrInvalidDocument = errors.New("identitydocument: invalid document")
)

type format struct {
	re                *regexp.Regexp
	ignoredCharacters string
	trimWhitespace    bool
	description       string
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
		src, err := dataSource.GetIdentityDocumentData()
		if err != nil {
			loadErr = fmt.Errorf("identitydocument: failed to load identity document data: %w", err)
			return
		}
		out := make(map[string]*country, len(src.GetCountryDocumentRules()))
		for code, rules := range src.GetCountryDocumentRules() {
			c := &country{formats: map[string]*format{}}
			for docType, f := range rules.GetDocuments() {
				re, err := regexp.Compile(f.GetPattern())
				if err != nil {
					loadErr = fmt.Errorf("identitydocument: bad pattern for %s %s: %w", code, docType, err)
					return
				}
				c.formats[docType] = &format{
					re:                re,
					ignoredCharacters: f.GetIgnoredCharacters(),
					trimWhitespace:    f.GetTrimWhitespace(),
					description:       f.GetDescription(),
				}
				c.types = append(c.types, docType)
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

// SupportedTypes returns the sorted document type codes a country defines. The
// country code is case-insensitive. It returns ErrUnsupportedCountry for an
// unknown country.
func SupportedTypes(countryCode string) ([]string, error) {
	c, err := lookup(countryCode)
	if err != nil {
		return nil, err
	}
	return append([]string(nil), c.types...), nil
}

// ValidateDocument checks a document number against the country's format for
// the document type. The country code is case-insensitive; the document type is
// case-sensitive. Whitespace trimming and ignored characters (e.g. NRIC dashes)
// follow the country's data. Failures wrap ErrUnsupportedCountry,
// ErrUnsupportedType or ErrInvalidDocument; the error text never includes the
// document value.
func ValidateDocument(countryCode, docType, value string) error {
	c, err := lookup(countryCode)
	if err != nil {
		return err
	}
	f, ok := c.formats[docType]
	if !ok {
		return fmt.Errorf("%w for this country", ErrUnsupportedType)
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
		return fmt.Errorf("%w: %s", ErrInvalidDocument, f.description)
	}
	return nil
}
