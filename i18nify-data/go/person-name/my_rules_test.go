package person_name

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// checkName applies a country's rules the way PersonNameRules documents them: trim when trim_whitespace is set,
// then the character-length range, the pattern and require_non_whitespace.
func checkName(r *PersonNameRules, name string) bool {
	if r.GetTrimWhitespace() {
		name = strings.TrimSpace(name)
	}
	if n := utf8.RuneCountInString(name); n < int(r.GetMinLength()) || n > int(r.GetMaxLength()) {
		return false
	}
	if r.GetRequireNonWhitespace() && strings.TrimSpace(name) == "" {
		return false
	}
	return regexp.MustCompile(r.GetAllowedPattern()).MatchString(name)
}

// The MY rules match what CFA accepts for a Malaysian beneficiary name (RegexMalaysianBeneficiaryName and
// Min/MaxBeneficiaryNameLength in cfa internal/fund_accounts), on the trimmed name.
func TestMYNameRules(t *testing.T) {
	data, err := GetPersonNameData()
	if err != nil {
		t.Fatalf("GetPersonNameData() error = %v", err)
	}
	r, ok := data.GetCountryNameRules()["MY"]
	if !ok {
		t.Fatal("no MY name rules")
	}

	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"plain name", "Aishah Binti Rahman", true},
		{"comma, as in CFA's example", "Tan, Mei Ling", true},
		{"at sign", "Ali @ Abu", true},
		{"ampersand, brackets, slash, underscore", "A&B (M) Sdn/Bhd_1", true},
		{"apostrophe, dot, hyphen, en dash", "O'Neil J. Lee-Tan – Jr", true},
		{"leading digit", "7 Eleven Malaysia", true},
		{"surrounding spaces are trimmed", "  Al Amin  ", true},
		{"3 characters after trimming", " Ali ", true},
		{"120 characters", "A" + strings.Repeat("b", 119), true},
		{"2 characters after trimming", "  Al  ", false},
		{"121 characters", "A" + strings.Repeat("b", 120), false},
		{"newline inside", "Aishah\nRahman", false},
		{"tab inside", "Aishah\tRahman", false},
		{"vertical tab inside", "Aishah\vRahman", false},
		{"starts with a dot", "...Ali", false},
		{"starts with a hyphen", "-- Ali", false},
		{"only spaces", "      ", false},
		{"non-ASCII letter", "Zoë Tan", false},
		{"disallowed character", "Ali #1", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := checkName(r, tc.in); got != tc.want {
				t.Errorf("checkName(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
