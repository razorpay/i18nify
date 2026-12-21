// Package banknetworkcodes maps the bank ids a payment network uses to name a
// bank (e.g. PayNet's FPX buyer bank ids such as "MBB0228") to Razorpay's bank
// code for that bank and segment (e.g. "MBBE", or "PBBN_C" for a corporate id),
// from the i18nify bankcodes/network-codes data (one file per country, e.g.
// MY.json). For SWIFT, IFSC or routing numbers use the bankcodes module.
package banknetworkcodes

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/bankcodes/network-codes"
)

// Segments a network bank id can belong to.
const (
	SegmentRetail    = "retail"
	SegmentCorporate = "corporate"
)

// NetworkPayNet is PayNet's network (Malaysia): FPX and Direct Debit (FPX
// recurring) buyer bank ids.
const NetworkPayNet = "paynet"

var (
	// ErrUnsupportedCountry is returned when no networks exist for the country.
	ErrUnsupportedCountry = errors.New("banknetworkcodes: unsupported country")
	// ErrUnsupportedNetwork is returned when the country defines no such network.
	ErrUnsupportedNetwork = errors.New("banknetworkcodes: unsupported network")
	// ErrUnknownBank is returned when the network has no bank with the id.
	ErrUnknownBank = errors.New("banknetworkcodes: unknown network bank id")
)

// Bank is what a network bank id maps to.
type Bank struct {
	// Code is Razorpay's bank code (e.g. "MBBE", or "PBBN_C" for a corporate id).
	Code string
	// Segment is SegmentRetail or SegmentCorporate.
	Segment string
}

// networkBanks maps a network's bank ids to their banks.
type networkBanks = map[string]Bank

var (
	countriesOnce sync.Once
	countries     map[string]bool
	countriesErr  error

	mu        sync.Mutex
	byCountry = map[string]map[string]networkBanks{}
)

// supported reports whether the data has a file for the (uppercase) country.
func supported(code string) (bool, error) {
	countriesOnce.Do(func() {
		codes, err := dataSource.GetAvailableCountryCodes()
		if err != nil {
			countriesErr = fmt.Errorf("banknetworkcodes: failed to list countries: %w", err)
			return
		}
		countries = make(map[string]bool, len(codes))
		for _, c := range codes {
			countries[strings.ToUpper(c)] = true
		}
	})
	return countries[code], countriesErr
}

// load returns the country's networks, keyed by lowercase network code, built
// once per country from its data file.
func load(countryCode string) (map[string]networkBanks, error) {
	code := strings.ToUpper(strings.TrimSpace(countryCode))
	ok, err := supported(code)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCountry, countryCode)
	}
	mu.Lock()
	defer mu.Unlock()
	if networks, ok := byCountry[code]; ok {
		return networks, nil
	}
	src, err := dataSource.GetBankNetworks(code)
	if err != nil {
		return nil, fmt.Errorf("banknetworkcodes: failed to load %s data: %w", code, err)
	}
	networks := make(map[string]networkBanks, len(src.GetNetworks()))
	for name, n := range src.GetNetworks() {
		banks := make(networkBanks, len(n.GetBanks()))
		for id, b := range n.GetBanks() {
			banks[strings.ToUpper(id)] = Bank{Code: b.GetBankCode(), Segment: b.GetSegment()}
		}
		networks[strings.ToLower(name)] = banks
	}
	byCountry[code] = networks
	return networks, nil
}

func network(countryCode, networkName string) (networkBanks, error) {
	networks, err := load(countryCode)
	if err != nil {
		return nil, err
	}
	banks, ok := networks[strings.ToLower(strings.TrimSpace(networkName))]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedNetwork, networkName)
	}
	return banks, nil
}

// Lookup returns the bank a network bank id names. Country, network and id are
// case-insensitive and trimmed. Failures wrap ErrUnsupportedCountry,
// ErrUnsupportedNetwork or ErrUnknownBank.
func Lookup(countryCode, networkName, networkBankID string) (Bank, error) {
	banks, err := network(countryCode, networkName)
	if err != nil {
		return Bank{}, err
	}
	b, ok := banks[strings.ToUpper(strings.TrimSpace(networkBankID))]
	if !ok {
		return Bank{}, fmt.Errorf("%w: %q", ErrUnknownBank, networkBankID)
	}
	return b, nil
}

// NetworkBankIDs returns the network's bank ids, sorted. Failures wrap
// ErrUnsupportedCountry or ErrUnsupportedNetwork.
func NetworkBankIDs(countryCode, networkName string) ([]string, error) {
	banks, err := network(countryCode, networkName)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(banks))
	for id := range banks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}
