package currency

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertToMinorUnitString(t *testing.T) {
	cases := []struct{ code, in, want string }{
		{"MYR", "1234.5", "123450"},
		{"MYR", "1234.50", "123450"},
		{"MYR", "1234.500000", "123450"},
		{"MYR", " 1 ", "100"},
		{"MYR", "0.01", "1"},
		{"MYR", "000000000000000000001234.560000", "123456"},
		{"MYR", "-12.30", "-1230"},
		{"MYR", "-0.00", "0"},
		{"MYR", "123456789012345678901234.99", "12345678901234567890123499"},
		{"JPY", "500", "500"},
		{"JPY", "500.000", "500"},
		{"KWD", "1.234", "1234"},
	}
	for _, c := range cases {
		got, err := ConvertToMinorUnitString(c.code, c.in)
		require.NoError(t, err, c.in)
		assert.Equal(t, c.want, got, c.in)
	}
}

func TestConvertToMinorUnitStringErrors(t *testing.T) {
	for _, in := range []string{"", ".", "1.", ".5", "1,234.50", "1e3", "+1", "RM1", "1.2.3", "0x10"} {
		_, err := ConvertToMinorUnitString("MYR", in)
		assert.ErrorIs(t, err, ErrInvalidAmountString, in)
	}
	for _, c := range []struct{ code, in string }{{"MYR", "1.005"}, {"MYR", "0.001"}, {"JPY", "1.5"}} {
		_, err := ConvertToMinorUnitString(c.code, c.in)
		assert.ErrorIs(t, err, ErrAmountTooPrecise, c.in)
	}
	_, err := ConvertToMinorUnitString("XXZ", "1")
	assert.Error(t, err)
}

func TestConvertToMajorUnitString(t *testing.T) {
	cases := []struct{ code, in, want string }{
		{"MYR", "123450", "1234.50"},
		{"MYR", "1", "0.01"},
		{"MYR", "0", "0.00"},
		{"MYR", "100", "1.00"},
		{"MYR", " 007 ", "0.07"},
		{"MYR", "-1230", "-12.30"},
		{"MYR", "12345678901234567890123499", "123456789012345678901234.99"},
		{"JPY", "500", "500"},
		{"KWD", "5", "0.005"},
	}
	for _, c := range cases {
		got, err := ConvertToMajorUnitString(c.code, c.in)
		require.NoError(t, err, c.in)
		assert.Equal(t, c.want, got, c.in)
	}
}

func TestConvertToMajorUnitStringErrors(t *testing.T) {
	for _, in := range []string{"", "1.0", "12.30", "+1", "1e3", "abc"} {
		_, err := ConvertToMajorUnitString("MYR", in)
		assert.ErrorIs(t, err, ErrInvalidAmountString, in)
	}
	_, err := ConvertToMajorUnitString("XXZ", "1")
	assert.Error(t, err)
}

func TestExactConversionRoundTrips(t *testing.T) {
	for _, sen := range []string{"0", "1", "99", "100", "123456", "999999999999999999999"} {
		major, err := ConvertToMajorUnitString("MYR", sen)
		require.NoError(t, err)
		back, err := ConvertToMinorUnitString("MYR", major)
		require.NoError(t, err)
		assert.Equal(t, sen, back)
	}
}
