package personname

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Accept/reject table for MY beneficiary and contact names. It mirrors the name
// rule in Batch's my_* validate configs (pattern ^[A-Za-z0-9\s\.\/@'\-]*$,
// 3-60 characters) and the name cases of MyBulkUploadsJobConfigTest.
func TestValidateNameMY(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		// Cases ported from MyBulkUploadsJobConfigTest.
		{"slash (a/l)", "Muthu a/l Rajan", false},
		{"at sign", "Ahmad @ Ali", false},
		{"apostrophe and hyphen", "O'Neil-Tan", false},
		{"angle brackets rejected", "Bad<Name>", true},

		// Length boundaries, counted in characters as given.
		{"empty", "", true},
		{"2 chars rejected", "Al", true},
		{"3 chars accepted", "Ali", false},
		{"60 chars accepted", strings.Repeat("a", 60), false},
		{"61 chars rejected", strings.Repeat("a", 61), true},
		{"length is not trimmed (2 chars plus space)", "Al ", false},

		// Whitespace-only is not a name even though it satisfies length and pattern.
		{"whitespace-only rejected", "   ", true},
		{"tab-only rejected", "\t\t\t", true},

		// Allowed punctuation, each on its own.
		{"dot accepted", "A.B", false},
		{"slash accepted", "A/B", false},
		{"at accepted", "A@B", false},
		{"apostrophe accepted", "A'B", false},
		{"hyphen accepted", "A-B", false},
		{"digit accepted", "Ali 2nd", false},

		// Everything else is rejected.
		{"comma rejected", "Tan, Ah Kow", true},
		{"underscore rejected", "Ali_Baba", true},
		{"parenthesis rejected", "Ali (Baba)", true},
		{"accented letter rejected (ASCII letters only)", "José Tan", true},
		{"non-latin rejected", "阿里巴巴", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateName("MY", tc.input)
			if tc.wantErr {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, ErrInvalidName), "want ErrInvalidName, got %v", err)
				return
			}
			assert.NoError(t, err)
		})
	}
}

func TestValidateNameCountryCodeIsCaseInsensitive(t *testing.T) {
	assert.NoError(t, ValidateName("my", "Ali"))
	assert.Error(t, ValidateName("my", "Al"))
}

func TestValidateNameUnsupportedCountry(t *testing.T) {
	for _, cc := range []string{"XX", "", "IN"} {
		err := ValidateName(cc, "Ali")
		assert.True(t, errors.Is(err, ErrUnsupportedCountry), "country %q: got %v", cc, err)
	}
}

func TestGetNameRules(t *testing.T) {
	rules, err := GetNameRules("MY")
	assert.NoError(t, err)
	assert.Equal(t, 3, rules.MinLength)
	assert.Equal(t, 60, rules.MaxLength)
	assert.NotEmpty(t, rules.AllowedPattern)
	assert.NotEmpty(t, rules.Description)
	assert.True(t, rules.RequireNonWhitespace)

	_, err = GetNameRules("XX")
	assert.True(t, errors.Is(err, ErrUnsupportedCountry))
}
