package paymentalias_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/razorpay/i18nify/packages/i18nify-go/modules/paymentalias"
)

func TestSupportedTypes(t *testing.T) {
	got, err := paymentalias.SupportedTypes("MY")
	require.NoError(t, err)
	assert.Equal(t, []string{"ARMN", "BREG", "NRIC", "PSPT"}, got)

	got, err = paymentalias.SupportedTypes("my")
	require.NoError(t, err)
	assert.Len(t, got, 4)

	_, err = paymentalias.SupportedTypes("ZZ")
	assert.ErrorIs(t, err, paymentalias.ErrUnsupportedCountry)
}

func TestSupportedTypesExcludesUnlistedTypes(t *testing.T) {
	got, _ := paymentalias.SupportedTypes("MY")
	for _, pt := range []string{"MBNO", "mbno", "", "MOBILE", "IFSC"} {
		assert.NotContains(t, got, pt, pt)
	}
}

func TestValidateAlias(t *testing.T) {
	cases := []struct {
		name, aliasType, value string
		ok                   bool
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
		{"unknown type", "MBNO", "+60123456789", false},
		{"lowercase type", "nric", "880101015555", false},
		{"empty type", "", "880101015555", false},
	}
	for _, tc := range cases {
		err := paymentalias.ValidateAlias("MY", tc.aliasType, tc.value)
		if tc.ok {
			assert.NoError(t, err, tc.name)
		} else {
			assert.Error(t, err, tc.name)
		}
	}
}

func TestValidateAliasCountryCaseInsensitive(t *testing.T) {
	assert.NoError(t, paymentalias.ValidateAlias("my", "NRIC", "880101015555"))
}

func TestValidateAliasSentinels(t *testing.T) {
	err := paymentalias.ValidateAlias("ZZ", "NRIC", "880101015555")
	assert.True(t, errors.Is(err, paymentalias.ErrUnsupportedCountry))

	err = paymentalias.ValidateAlias("MY", "MBNO", "+60123456789")
	assert.True(t, errors.Is(err, paymentalias.ErrUnsupportedType))

	err = paymentalias.ValidateAlias("MY", "NRIC", "123")
	assert.True(t, errors.Is(err, paymentalias.ErrInvalidAlias))
}

func TestErrorsNeverContainValue(t *testing.T) {
	const secret = "S3CR3T-9988#"
	for _, args := range [][3]string{
		{"MY", "NRIC", secret},
		{"MY", "PSPT", secret},
		{"MY", secret, secret},
	} {
		err := paymentalias.ValidateAlias(args[0], args[1], args[2])
		require.Error(t, err)
		assert.False(t, strings.Contains(err.Error(), secret), err.Error())
	}
}
