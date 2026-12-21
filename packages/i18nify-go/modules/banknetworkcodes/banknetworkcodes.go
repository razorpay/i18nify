// Package banknetworkcodes maps the bank ids a payment network uses to name a
// bank (e.g. PayNet's FPX buyer bank ids such as "MBB0228") to Razorpay's bank
// code for that bank and segment (e.g. "MBBE", or "PBBN_C" for a corporate id),
// from the i18nify bank-network-codes data package. For SWIFT, IFSC or routing
// numbers use the bankcodes module.
package banknetworkcodes

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/bank-network-codes"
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
	byCountry map[string]map[string]networkBanks
	loadOnce  sync.Once
	loadErr   error
)

func load() (map[string]map[string]networkBanks, error) {
	loadOnce.Do(func() {
		src, err := dataSource.GetBankNetworkCodesData()
		if err != nil {
			loadErr = fmt.Errorf("banknetworkcodes: failed to load bank network codes data: %w", err)
			return
		}
		out := make(map[string]map[string]networkBanks, len(src.GetCountryBankNetworks()))
		for cc, c := range src.GetCountryBankNetworks() {
			networks := make(map[string]networkBanks, len(c.GetNetworks()))
			for name, n := range c.GetNetworks() {
				banks := make(networkBanks, len(n.GetBanks()))
				for id, b := range n.GetBanks() {
					banks[strings.ToUpper(id)] = Bank{Code: b.GetBankCode(), Segment: b.GetSegment()}
				}
				networks[strings.ToLower(name)] = banks
			}
			out[strings.ToUpper(cc)] = networks
		}
		byCountry = out
	})
	return byCountry, loadErr
}

func network(countryCode, networkName string) (networkBanks, error) {
	all, err := load()
	if err != nil {
		return nil, err
	}
	networks, ok := all[strings.ToUpper(strings.TrimSpace(countryCode))]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedCountry, countryCode)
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
