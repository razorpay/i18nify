package personname

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Accept/reject table for MY beneficiary and contact names. It mirrors what CFA
// accepts for a Malaysian beneficiary name (RegexMalaysianBeneficiaryName,
// 3-120 characters on the trimmed name, in cfa internal/fund_accounts).
func TestValidateNameMY(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"slash (a/l)", "Muthu a/l Rajan", false},
		{"at sign", "Ahmad @ Ali", false},
		{"apostrophe and hyphen", "O'Neil-Tan", false},
		{"angle brackets rejected", "Bad<Name>", true},

		// Length boundaries, counted in characters on the trimmed name.
		{"empty", "", true},
		{"2 chars rejected", "Al", true},
		{"3 chars accepted", "Ali", false},
		{"120 chars accepted", "A" + strings.Repeat("a", 119), false},
		{"121 chars rejected", "A" + strings.Repeat("a", 120), true},
		{"trimmed before the length check", "  Al  ", true},
		{"surrounding spaces trimmed", "  Ali  ", false},

		// Whitespace: only a plain space inside a name.
		{"whitespace-only rejected", "   ", true},
		{"tab-only rejected", "\t\t\t", true},
		{"tab inside rejected", "Ali\tBaba", true},
		{"newline inside rejected", "Ali\nBaba", true},
		{"vertical tab inside rejected", "Ali\vBaba", true},

		// Must start with a letter or digit.
		{"leading dot rejected", "...Ali", true},
		{"leading hyphen rejected", "-- Ali", true},
		{"leading digit accepted", "7 Eleven", false},

		// Allowed punctuation, each on its own.
		{"dot accepted", "A.B", false},
		{"slash accepted", "A/B", false},
		{"at accepted", "A@B", false},
		{"apostrophe accepted", "A'B", false},
		{"hyphen accepted", "A-B", false},
		{"en dash accepted", "A–B", false},
		{"comma accepted", "Tan, Mei Ling", false},
		{"ampersand accepted", "A&B", false},
		{"underscore accepted", "Ali_Baba", false},
		{"parenthesis accepted", "Ali (Baba)", false},
		{"digit accepted", "Ali 2nd", false},

		// Everything else is rejected.
		{"hash rejected", "Ali #1", true},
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
	assert.Equal(t, 120, rules.MaxLength)
	assert.NotEmpty(t, rules.AllowedPattern)
	assert.NotEmpty(t, rules.Description)
	assert.True(t, rules.RequireNonWhitespace)
	assert.True(t, rules.TrimWhitespace)

	_, err = GetNameRules("XX")
	assert.True(t, errors.Is(err, ErrUnsupportedCountry))
}
