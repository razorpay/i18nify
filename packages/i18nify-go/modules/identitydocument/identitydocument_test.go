package identitydocument_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/razorpay/i18nify/packages/i18nify-go/modules/identitydocument"
)

func TestSupportedTypes(t *testing.T) {
	got, err := identitydocument.SupportedTypes("MY")
	require.NoError(t, err)
	assert.Equal(t, []string{"ARMN", "BREG", "NRIC", "PSPT"}, got)

	got, err = identitydocument.SupportedTypes("my")
	require.NoError(t, err)
	assert.Len(t, got, 4)

	_, err = identitydocument.SupportedTypes("ZZ")
	assert.ErrorIs(t, err, identitydocument.ErrUnsupportedCountry)
}

func TestSupportedTypesExcludesNonDocuments(t *testing.T) {
	got, _ := identitydocument.SupportedTypes("MY")
	for _, pt := range []string{"MBNO", "mbno", "", "MOBILE", "IFSC"} {
		assert.NotContains(t, got, pt, pt)
	}
}

func TestValidateDocument(t *testing.T) {
	cases := []struct {
		name, docType, value string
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
		err := identitydocument.ValidateDocument("MY", tc.docType, tc.value)
		if tc.ok {
			assert.NoError(t, err, tc.name)
		} else {
			assert.Error(t, err, tc.name)
		}
	}
}

func TestValidateDocumentCountryCaseInsensitive(t *testing.T) {
	assert.NoError(t, identitydocument.ValidateDocument("my", "NRIC", "880101015555"))
}

func TestValidateDocumentSentinels(t *testing.T) {
	err := identitydocument.ValidateDocument("ZZ", "NRIC", "880101015555")
	assert.True(t, errors.Is(err, identitydocument.ErrUnsupportedCountry))

	err = identitydocument.ValidateDocument("MY", "MBNO", "+60123456789")
	assert.True(t, errors.Is(err, identitydocument.ErrUnsupportedType))

	err = identitydocument.ValidateDocument("MY", "NRIC", "123")
	assert.True(t, errors.Is(err, identitydocument.ErrInvalidDocument))
}

func TestErrorsNeverContainValue(t *testing.T) {
	const secret = "S3CR3T-9988#"
	for _, args := range [][3]string{
		{"MY", "NRIC", secret},
		{"MY", "PSPT", secret},
		{"MY", secret, secret},
	} {
		err := identitydocument.ValidateDocument(args[0], args[1], args[2])
		require.Error(t, err)
		assert.False(t, strings.Contains(err.Error(), secret), err.Error())
	}
}
