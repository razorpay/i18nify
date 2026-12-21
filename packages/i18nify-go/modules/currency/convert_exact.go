package currency

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

var (
	// ErrInvalidAmountString is returned when an amount is not a plain decimal
	// (digits, optionally a '.' and digits, optionally a leading '-').
	ErrInvalidAmountString = errors.New("currency: invalid amount")
	// ErrAmountTooPrecise is returned when a major-unit amount has a non-zero
	// digit finer than the currency's minor unit (e.g. "1.005" in MYR).
	ErrAmountTooPrecise = errors.New("currency: amount finer than the minor unit")
)

var minorAmountPattern = regexp.MustCompile(`^-?[0-9]+$`)

func minorUnitDigits(code string) (int, error) {
	info, err := GetCurrencyInformation(code)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(info.MinorUnit)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("currency: malformed minor_unit for %s", code)
	}
	return n, nil
}

// ConvertToMinorUnitString converts a decimal amount in major units to minor
// units exactly, as an integer string: ("MYR", "1234.5") is "123450" sen. Unlike
// ConvertToMinorUnit it never goes through float64, so it is safe for any
// length of amount. Surrounding whitespace is ignored; trailing zeros past the
// minor unit are accepted ("1.500000"), a non-zero digit there fails with
// ErrAmountTooPrecise. A malformed amount fails with ErrInvalidAmountString.
func ConvertToMinorUnitString(code, amount string) (string, error) {
	digits, err := minorUnitDigits(code)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(amount)
	if !amountPattern.MatchString(s) {
		return "", ErrInvalidAmountString
	}
	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > digits {
		if strings.TrimRight(frac[digits:], "0") != "" {
			return "", ErrAmountTooPrecise
		}
		frac = frac[:digits]
	}
	frac += strings.Repeat("0", digits-len(frac))
	n, _ := new(big.Int).SetString(whole+frac, 10)
	return n.String(), nil
}

// ConvertToMajorUnitString converts an integer amount in minor units to major
// units exactly, with exactly the currency's minor-unit decimals: ("MYR",
// "123450") is "1234.50" ringgit and ("JPY", "500") is "500". Surrounding
// whitespace is ignored; anything but an integer fails with
// ErrInvalidAmountString.
func ConvertToMajorUnitString(code, amount string) (string, error) {
	digits, err := minorUnitDigits(code)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(amount)
	if !minorAmountPattern.MatchString(s) {
		return "", ErrInvalidAmountString
	}
	n, _ := new(big.Int).SetString(s, 10)
	sign := ""
	if n.Sign() < 0 {
		sign = "-"
		n.Neg(n)
	}
	str := n.String()
	if digits == 0 {
		return sign + str, nil
	}
	if len(str) <= digits {
		str = strings.Repeat("0", digits-len(str)+1) + str
	}
	cut := len(str) - digits
	return sign + str[:cut] + "." + str[cut:], nil
}
