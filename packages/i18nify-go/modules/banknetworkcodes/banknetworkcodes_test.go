package banknetworkcodes_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	dataSource "github.com/razorpay/i18nify/i18nify-data/go/bankcodes/network-codes"

	"github.com/razorpay/i18nify/packages/i18nify-go/modules/banknetworkcodes"
)

func TestLookup(t *testing.T) {
	cases := []struct {
		country, network, id string
		want                 banknetworkcodes.Bank
	}{
		{"MY", "paynet", "MBB0228", banknetworkcodes.Bank{Code: "MBBE", Segment: banknetworkcodes.SegmentRetail}},
		{"my", "PayNet", " mbb0228 ", banknetworkcodes.Bank{Code: "MBBE", Segment: banknetworkcodes.SegmentRetail}},
		{"MY", banknetworkcodes.NetworkPayNet, "BCBB0235", banknetworkcodes.Bank{Code: "CIBB", Segment: banknetworkcodes.SegmentRetail}},
		{"MY", banknetworkcodes.NetworkPayNet, "PBB0234", banknetworkcodes.Bank{Code: "PBBN_C", Segment: banknetworkcodes.SegmentCorporate}},
		{"MY", banknetworkcodes.NetworkPayNet, "MB2U0227", banknetworkcodes.Bank{Code: "MB2U", Segment: banknetworkcodes.SegmentRetail}},
	}
	for _, c := range cases {
		got, err := banknetworkcodes.Lookup(c.country, c.network, c.id)
		require.NoError(t, err, c.id)
		assert.Equal(t, c.want, got, c.id)
	}
}

func TestLookupErrors(t *testing.T) {
	_, err := banknetworkcodes.Lookup("ZZ", "paynet", "MBB0228")
	assert.ErrorIs(t, err, banknetworkcodes.ErrUnsupportedCountry)

	_, err = banknetworkcodes.Lookup("MY", "swift", "MBB0228")
	assert.ErrorIs(t, err, banknetworkcodes.ErrUnsupportedNetwork)

	for _, id := range []string{"", "MBBE", "MBB0229", "MBB0228X"} {
		_, err = banknetworkcodes.Lookup("MY", "paynet", id)
		assert.ErrorIs(t, err, banknetworkcodes.ErrUnknownBank, id)
	}
}

func TestEveryPayNetBankHasACodeAndSegment(t *testing.T) {
	ids, err := banknetworkcodes.NetworkBankIDs("MY", "paynet")
	require.NoError(t, err)
	src, err := dataSource.GetBankNetworks("MY")
	require.NoError(t, err)
	assert.Len(t, ids, len(src.GetNetworks()["paynet"].GetBanks()), "every id in the data is listed")
	assert.IsIncreasing(t, ids)
	for _, id := range ids {
		b, err := banknetworkcodes.Lookup("MY", "paynet", id)
		require.NoError(t, err, id)
		assert.NotEmpty(t, b.Code, id)
		assert.Contains(t, []string{banknetworkcodes.SegmentRetail, banknetworkcodes.SegmentCorporate}, b.Segment, id)
	}
}

func TestLookupRejectsCountryCodesThatAreNotFiles(t *testing.T) {
	for _, cc := range []string{"", "IN", "../MY", "MY.json", "data/MY"} {
		_, err := banknetworkcodes.Lookup(cc, "paynet", "MBB0228")
		assert.ErrorIs(t, err, banknetworkcodes.ErrUnsupportedCountry, cc)
	}
}

func TestLookupIsSafeConcurrently(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := banknetworkcodes.Lookup("MY", "paynet", "MBB0228")
			assert.NoError(t, err)
			assert.Equal(t, "MBBE", b.Code)
		}()
	}
	wg.Wait()
}
