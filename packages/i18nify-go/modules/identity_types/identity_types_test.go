package identity_types

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/identity_types"
)

// ---- GetIdentityTypes ----

func TestGetIdentityTypes_Malaysia(t *testing.T) {
	types := GetIdentityTypes("MY")
	require.Len(t, types, 6)

	codes := make([]string, len(types))
	for i, it := range types {
		codes[i] = it.Code
	}
	assert.Equal(t, []string{
		"nric", "old_nric", "passport", "business_registration", "army_number", "police_number",
	}, codes, "MY types must keep the data order")

	for _, it := range types {
		assert.NotEmpty(t, it.Name)
		assert.Contains(t, []string{"individual", "business"}, it.Holder)
	}
	assert.Equal(t, "business", types[3].Holder, "business_registration is held by a business")
}

func TestGetIdentityTypes_PassportOnlyCountry(t *testing.T) {
	types := GetIdentityTypes("SG")
	require.Len(t, types, 1)
	assert.Equal(t, "passport", types[0].Code)
	assert.Equal(t, "individual", types[0].Holder)
	assert.NotEmpty(t, types[0].Regex)
}

func TestGetIdentityTypes_CaseInsensitiveAndTrimmed(t *testing.T) {
	assert.Equal(t, GetIdentityTypes("MY"), GetIdentityTypes("my"))
	assert.Equal(t, GetIdentityTypes("MY"), GetIdentityTypes("  My "))
}

func TestGetIdentityTypes_AbsentTerritory(t *testing.T) {
	for _, cc := range []string{"AQ", "BV", "GS", "HM", "TF", "UM"} {
		types := GetIdentityTypes(cc)
		assert.NotNil(t, types, "%s should return an empty slice, not nil", cc)
		assert.Empty(t, types, "%s has no identity types", cc)
	}
}

func TestGetIdentityTypes_UnknownOrEmptyCountry(t *testing.T) {
	assert.Empty(t, GetIdentityTypes("ZZ"))
	assert.Empty(t, GetIdentityTypes(""))
}

func TestGetIdentityTypes_ReturnsCopy(t *testing.T) {
	types := GetIdentityTypes("MY")
	types[0].Code = "changed"
	assert.Equal(t, "nric", GetIdentityTypes("MY")[0].Code)
}

// ---- IsValidIdentityNumber ----

func TestIsValidIdentityNumber_Malaysia(t *testing.T) {
	tests := []struct {
		identityType string
		value        string
		want         bool
	}{
		{"nric", "900101145678", true},
		{"nric", "90010114567", false},    // 11 digits
		{"nric", "900101-14-5678", false}, // dashes not allowed
		{"old_nric", "A1234567", true},
		{"old_nric", "a1234567", true},
		{"old_nric", "12345678", false},
		{"passport", "A12345678", true},
		{"passport", "A1234567890123456789", false}, // 20 chars
		{"passport", "A1234-567", false},
		{"business_registration", "201901012345", true},
		{"business_registration", "SSM-12345", false},
		{"army_number", "123456", true},
		{"army_number", "T123456", false},
		{"police_number", "RF/123456", true},
		{"police_number", "RF-123456", false},
	}
	for _, tt := range tests {
		t.Run(tt.identityType+"/"+tt.value, func(t *testing.T) {
			assert.Equal(t, tt.want, IsValidIdentityNumber("MY", tt.identityType, tt.value))
		})
	}
}

func TestIsValidIdentityNumber_PassportWithRegex(t *testing.T) {
	assert.True(t, IsValidIdentityNumber("SG", "passport", "K1234567A"))
	assert.True(t, IsValidIdentityNumber("SG", "passport", " K1234567A "), "surrounding spaces are ignored")
	assert.False(t, IsValidIdentityNumber("SG", "passport", "12345"))
	assert.True(t, IsValidIdentityNumber("SG", "passport", "k1234567a"), "value is upper-cased before the match")

	assert.True(t, IsValidIdentityNumber("IN", "passport", "J1234567"))
	assert.False(t, IsValidIdentityNumber("IN", "passport", "J12345678"))

	assert.True(t, IsValidIdentityNumber("US", "passport", "A12345678"))
	assert.True(t, IsValidIdentityNumber("US", "passport", "123456789"))
	assert.False(t, IsValidIdentityNumber("US", "passport", "AB1234567"))
}

func TestIsValidIdentityNumber_PassportWithoutRegex(t *testing.T) {
	// AD passport has no published format: any non-empty value is accepted.
	types := GetIdentityTypes("AD")
	require.Len(t, types, 1)
	require.Empty(t, types[0].Regex)

	assert.True(t, IsValidIdentityNumber("AD", "passport", "anything-123"))
	assert.False(t, IsValidIdentityNumber("AD", "passport", ""))
	assert.False(t, IsValidIdentityNumber("AD", "passport", "   "))
}

func TestIsValidIdentityNumber_UnknownCountryOrType(t *testing.T) {
	assert.False(t, IsValidIdentityNumber("ZZ", "passport", "K1234567A"))
	assert.False(t, IsValidIdentityNumber("AQ", "passport", "K1234567A"))
	assert.False(t, IsValidIdentityNumber("", "passport", "K1234567A"))
	assert.False(t, IsValidIdentityNumber("SG", "nric", "S1234567D"), "SG has no nric type in the data")
	assert.False(t, IsValidIdentityNumber("MY", "", "900101145678"))
}

func TestIsValidIdentityNumber_CaseInsensitiveCountryAndType(t *testing.T) {
	assert.True(t, IsValidIdentityNumber("my", "nric", "900101145678"))
	assert.True(t, IsValidIdentityNumber("sg", "passport", "K1234567A"))
	assert.True(t, IsValidIdentityNumber("MY", "NRIC", "900101145678"))
}

func TestIsValidIdentityNumber_EmptyValue(t *testing.T) {
	assert.False(t, IsValidIdentityNumber("MY", "nric", ""))
}

// ---- Data checks ----

// Every example must match its regex, every regex must compile in Go (RE2),
// and a type without a regex must accept its example when one is given.
func TestData_ExamplesMatchRegex(t *testing.T) {
	d, err := dataSource.GetIdentityTypesData()
	require.NoError(t, err)
	require.NotEmpty(t, d.GetCountryIdentityTypes())

	for cc, list := range d.GetCountryIdentityTypes() {
		require.NotEmpty(t, list.GetIdentityTypes(), "%s has no identity types", cc)
		seen := map[string]bool{}
		for _, it := range list.GetIdentityTypes() {
			assert.False(t, seen[it.GetCode()], "%s: duplicate code %q", cc, it.GetCode())
			seen[it.GetCode()] = true
			assert.Contains(t, []string{"individual", "business"}, it.GetHolder(), "%s/%s holder", cc, it.GetCode())

			if it.GetRegex() == "" {
				continue
			}
			re, err := regexp.Compile("^(?:" + it.GetRegex() + ")$")
			require.NoError(t, err, "%s/%s regex must compile", cc, it.GetCode())
			assert.NotEmpty(t, it.GetExample(), "%s/%s has a regex but no example", cc, it.GetCode())
			assert.True(t, re.MatchString(it.GetExample()), "%s/%s example %q must match %q", cc, it.GetCode(), it.GetExample(), it.GetRegex())
			assert.True(t, IsValidIdentityNumber(cc, it.GetCode(), it.GetExample()), "%s/%s example must validate", cc, it.GetCode())
		}
	}
}

func TestData_EveryCountryHasPassport(t *testing.T) {
	d, err := dataSource.GetIdentityTypesData()
	require.NoError(t, err)
	assert.Len(t, d.GetCountryIdentityTypes(), 243)
	for cc := range d.GetCountryIdentityTypes() {
		found := false
		for _, it := range GetIdentityTypes(cc) {
			if it.Code == "passport" {
				found = true
			}
		}
		assert.True(t, found, "%s should have a passport type", cc)
	}
}
