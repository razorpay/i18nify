package payoutalias_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/razorpay/i18nify/packages/i18nify-go/modules/payoutalias"
)

func TestSupportedTypes(t *testing.T) {
	got, err := payoutalias.SupportedTypes("MY")
	require.NoError(t, err)
	assert.Equal(t, []string{"ARMN", "BREG", "MBNO", "NRIC", "PSPT"}, got)

	got, err = payoutalias.SupportedTypes("my")
	require.NoError(t, err)
	assert.Len(t, got, 5)

	_, err = payoutalias.SupportedTypes("ZZ")
	assert.ErrorIs(t, err, payoutalias.ErrUnsupportedCountry)
}

func TestSupportedTypesExcludesUnlistedTypes(t *testing.T) {
	got, _ := payoutalias.SupportedTypes("MY")
	for _, pt := range []string{"mbno", "", "MOBILE", "IFSC"} {
		assert.NotContains(t, got, pt, pt)
	}
}

func TestValidateAlias(t *testing.T) {
	cases := []struct {
		name, aliasType, value string
		ok                     bool
	}{
		{"nric plain", "NRIC", "880101015555", true},
		{"nric dashes", "NRIC", "880101-01-5555", true},
		{"nric spaces", "NRIC", " 880101 01 5555 ", true},
		{"nric 11 digits", "NRIC", "88010101555", false},
		{"nric 13 digits", "NRIC", "8801010155555", false},
		{"nric letters", "NRIC", "88010101555A", false},
		{"nric empty", "NRIC", "", false},
		{"nric plus sign", "NRIC", "+60123456789", false},
		{"pspt", "PSPT", "A12345678", true},
		{"pspt trimmed", "PSPT", "  A12345678\u0085", true},
		{"pspt allowed punctuation", "PSPT", "A1 @\\().,_-", true},
		{"pspt leading punct", "PSPT", "-A123", false},
		{"pspt illegal char", "PSPT", "A123#", false},
		{"pspt empty", "PSPT", "", false},
		{"pspt blank", "PSPT", "   ", false},
		{"breg", "BREG", "201901000005", true},
		{"breg old", "BREG", "123456-X", true},
		{"armn", "ARMN", "T/1234", false},
		{"armn ok", "ARMN", "T1234", true},
		{"mbno local", "MBNO", "0123456789", true},
		{"mbno +60", "MBNO", "+60123456789", true},
		{"mbno 60", "MBNO", "60123456789", true},
		{"mbno trunk 0 after +60", "MBNO", "+60 0123456789", true},
		{"mbno spaces", "MBNO", " 012 345 6789 ", true},
		{"mbno 10 digits after 1", "MBNO", "01234567890", true},
		{"mbno landline", "MBNO", "0312345678", false},
		{"mbno no prefix", "MBNO", "123456789", false},
		{"mbno too short", "MBNO", "012345678", false},
		{"mbno too long", "MBNO", "012345678901", false},
		{"mbno other country", "MBNO", "+65123456789", false},
		{"pspt over 255 chars", "PSPT", "A" + strings.Repeat("1", 255), false},
		{"pspt 255 chars", "PSPT", "A" + strings.Repeat("1", 254), true},
		{"breg over 255 chars", "BREG", "A" + strings.Repeat("1", 255), false},
		{"unknown type", "MOBILE", "+60123456789", false},
		{"lowercase type", "nric", "880101015555", false},
		{"empty type", "", "880101015555", false},
	}
	for _, tc := range cases {
		err := payoutalias.ValidateAlias("MY", tc.aliasType, tc.value)
		if tc.ok {
			assert.NoError(t, err, tc.name)
		} else {
			assert.Error(t, err, tc.name)
		}
	}
}

func TestValidateAliasCountryCaseInsensitive(t *testing.T) {
	assert.NoError(t, payoutalias.ValidateAlias("my", "NRIC", "880101015555"))
}

func TestValidateAliasSentinels(t *testing.T) {
	err := payoutalias.ValidateAlias("ZZ", "NRIC", "880101015555")
	assert.True(t, errors.Is(err, payoutalias.ErrUnsupportedCountry))

	err = payoutalias.ValidateAlias("MY", "IFSC", "HDFC0001234")
	assert.True(t, errors.Is(err, payoutalias.ErrUnsupportedType))

	err = payoutalias.ValidateAlias("MY", "NRIC", "123")
	assert.True(t, errors.Is(err, payoutalias.ErrInvalidAlias))
}

func TestErrorsNeverContainValue(t *testing.T) {
	const secret = "S3CR3T-9988#"
	for _, args := range [][3]string{
		{"MY", "NRIC", secret},
		{"MY", "PSPT", secret},
		{"MY", secret, secret},
	} {
		err := payoutalias.ValidateAlias(args[0], args[1], args[2])
		require.Error(t, err)
		assert.False(t, strings.Contains(err.Error(), secret), err.Error())
	}
}

func TestGetInfo(t *testing.T) {
	cases := []struct {
		aliasType, identityType string
		issuingCountry          bool
	}{
		{"MBNO", "", false},
		{"NRIC", "nric", false},
		{"PSPT", "passport", true},
		{"BREG", "business_registration", false},
		{"ARMN", "army_number", false},
	}
	for _, tc := range cases {
		info, err := payoutalias.GetInfo("my", tc.aliasType)
		require.NoError(t, err, tc.aliasType)
		assert.Equal(t, tc.identityType, info.IdentityType, tc.aliasType)
		assert.Equal(t, tc.issuingCountry, info.RequiresIssuingCountry, tc.aliasType)
		assert.Equal(t, 255, info.MaxLength, tc.aliasType)
		assert.NotEmpty(t, info.Description, tc.aliasType)
	}

	_, err := payoutalias.GetInfo("ZZ", "NRIC")
	assert.ErrorIs(t, err, payoutalias.ErrUnsupportedCountry)
	_, err = payoutalias.GetInfo("MY", "IFSC")
	assert.ErrorIs(t, err, payoutalias.ErrUnsupportedType)
}
