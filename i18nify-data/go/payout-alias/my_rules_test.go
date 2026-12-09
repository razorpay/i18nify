package payout_alias

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// checkAlias applies an AliasFormat the way it documents itself: max_length on the value as given, then trimming,
// ignored characters and the pattern.
func checkAlias(f *AliasFormat, v string) bool {
	if m := int(f.GetMaxLength()); m > 0 && utf8.RuneCountInString(v) > m {
		return false
	}
	if f.GetTrimWhitespace() {
		v = strings.TrimSpace(v)
	}
	if ic := f.GetIgnoredCharacters(); ic != "" {
		v = strings.Map(func(r rune) rune {
			if strings.ContainsRune(ic, r) {
				return -1
			}
			return r
		}, v)
	}
	return regexp.MustCompile(f.GetPattern()).MatchString(v)
}

// The MY formats match what CFA accepts for a DuitNow proxy (validateDuitNow in cfa internal/fund_accounts).
func TestMYAliasFormats(t *testing.T) {
	data, err := GetPayoutAliasData()
	if err != nil {
		t.Fatalf("GetPayoutAliasData() error = %v", err)
	}
	my, ok := data.GetCountryAliasRules()["MY"]
	if !ok {
		t.Fatal("no MY alias rules")
	}
	if my.GetScheme() != "duitnow" {
		t.Errorf("scheme = %q, want duitnow", my.GetScheme())
	}

	text256 := "A" + strings.Repeat("1", 255)
	cases := []struct {
		typ, in string
		want    bool
	}{
		{"MBNO", "0123456789", true},
		{"MBNO", "+60123456789", true},
		{"MBNO", "60123456789", true},
		{"MBNO", "+60 0123456789", true},
		{"MBNO", " 012 345 6789 ", true},
		{"MBNO", "01234567890", true},
		{"MBNO", "0312345678", false},
		{"MBNO", "123456789", false},
		{"MBNO", "012345678", false},
		{"MBNO", "012345678901", false},
		{"MBNO", "+65123456789", false},
		{"NRIC", "900101145523", true},
		{"NRIC", "900101-14-5523", true},
		{"NRIC", "900101 14 5523", true},
		{"NRIC", "90010114552", false},
		{"NRIC", "9001011455231", false},
		{"NRIC", "A00101145523", false},
		{"PSPT", "A12345678", true},
		{"PSPT", " A 1234567 ", true},
		{"PSPT", `A1@2\3(4)5.6_7,8-9`, true},
		{"PSPT", "-A1234567", false},
		{"PSPT", "A1234#567", false},
		{"PSPT", text256, false},
		{"BREG", "201901012345", true},
		{"BREG", "1234567-A", true},
		{"BREG", "2020-01!", false},
		{"BREG", text256, false},
		{"ARMN", "123456", true},
		{"ARMN", "T 12345", true},
		{"ARMN", ".123", false},
	}
	for _, tc := range cases {
		t.Run(tc.typ+"/"+tc.in, func(t *testing.T) {
			f, ok := my.GetAliases()[tc.typ]
			if !ok {
				t.Fatalf("no MY %s format", tc.typ)
			}
			if got := checkAlias(f, tc.in); got != tc.want {
				t.Errorf("checkAlias(%s, %q) = %v, want %v", tc.typ, tc.in, got, tc.want)
			}
		})
	}
}

// CFA requires an issuing country only for PSPT, and each identity-document alias names its identity_types code.
func TestMYAliasMetadata(t *testing.T) {
	data, err := GetPayoutAliasData()
	if err != nil {
		t.Fatalf("GetPayoutAliasData() error = %v", err)
	}
	aliases := data.GetCountryAliasRules()["MY"].GetAliases()
	want := map[string]struct {
		identityType   string
		issuingCountry bool
	}{
		"MBNO": {"", false},
		"NRIC": {"nric", false},
		"PSPT": {"passport", true},
		"BREG": {"business_registration", false},
		"ARMN": {"army_number", false},
	}
	if len(aliases) != len(want) {
		t.Errorf("MY has %d alias types, want %d", len(aliases), len(want))
	}
	for typ, w := range want {
		f := aliases[typ]
		if f.GetIdentityType() != w.identityType {
			t.Errorf("%s identity_type = %q, want %q", typ, f.GetIdentityType(), w.identityType)
		}
		if f.GetRequiresIssuingCountry() != w.issuingCountry {
			t.Errorf("%s requires_issuing_country = %v, want %v", typ, f.GetRequiresIssuingCountry(), w.issuingCountry)
		}
		if f.GetMaxLength() != 255 {
			t.Errorf("%s max_length = %d, want 255", typ, f.GetMaxLength())
		}
	}
}
