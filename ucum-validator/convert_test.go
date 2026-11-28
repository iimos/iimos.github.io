package main

import (
	"math/big"
	"os"
	"regexp"
	"strings"
	"testing"
)

func ratFromString(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("invalid rational %q in test", s)
	}
	return r
}

func TestValidateUnit(t *testing.T) {
	tests := []struct {
		name  string
		input string
		valid bool
	}{
		{"base unit", "m", true},
		{"metric prefix", "km", true},
		{"compound", "kg/m2", true},
		{"bracketed unit", "[degF]", true},
		{"bracket content", "[lb_av]", true},
		{"percent", "%", true},
		{"temperature", "Cel", true},
		{"ohmage", "Ohm", true},
		{"surrounding spaces", "  kg/m2  ", true},
		{"surrounding tab", "\tm\t", true},
		{"unknown unit", "zzz", false},
		{"spaces", "not a unit", false},
		{"empty", "", false},
		{"plain text", "hello world", false},
		{"unbalanced fraction", "m/", false},
		{"lowercase ohm", "ohm", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := validateUnit(tt.input)
			if res.Valid != tt.valid {
				t.Fatalf("validateUnit(%q).Valid = %v, want %v (reason: %q)",
					tt.input, res.Valid, tt.valid, res.Reason)
			}
			if res.Valid {
				if res.Reason != "UCUM is valid" {
					t.Errorf("validateUnit(%q).Reason = %q, want %q",
						tt.input, res.Reason, "UCUM is valid")
				}
				return
			}
			if res.Reason == "" {
				t.Errorf("validateUnit(%q) returned an empty reason for an invalid unit", tt.input)
			}
		})
	}
}

func TestParseNumber(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string // RatString
		ok    bool
	}{
		{"integer", "42", "42", true},
		{"decimal", "1.5", "3/2", true},
		{"comma decimal", "1,5", "3/2", true},
		{"trailing comma decimal", "2,", "2", true},
		{"negative", "-40", "-40", true},
		{"leading plus", "+2.5", "5/2", true},
		{"scientific", "1e-3", "1/1000", true},
		{"scientific comma", "1,5e2", "150", true},
		{"fraction", "1/3", "1/3", true},
		{"negative fraction", "-3/4", "-3/4", true},
		{"spaces as separators", " 1 234 ", "1234", true},
		{"non-breaking spaces", "1\u00a0234", "1234", true},
		{"apostrophes", "1'000'000", "1000000", true},
		{"zero", "0", "0", true},
		{"empty", "", "", false},
		{"only spaces", "   ", "", false},
		{"text", "abc", "", false},
		{"two commas", "1,5,5", "", false},
		{"comma and dot", "1.5,5", "", false},
		{"division by zero", "1/0", "", false},
		{"trailing garbage", "1.5kg", "", false},
		{"hex literal", "0x10", "", false},
		{"binary literal", "0b101", "", false},
		{"digit separators", "1_000", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNumber(tt.input)
			if tt.ok != (err == nil) {
				t.Fatalf("parseNumber(%q) error = %v, want ok=%v", tt.input, err, tt.ok)
			}
			if err != nil {
				return
			}
			if got.RatString() != tt.want {
				t.Errorf("parseNumber(%q) = %s, want %s", tt.input, got.RatString(), tt.want)
			}
		})
	}
}

func TestFormatRat(t *testing.T) {
	tests := []struct {
		name  string
		rat   string
		want  string
		exact bool
	}{
		{"zero", "0", "0", true},
		{"below zero", "-0/5", "0", true},
		{"integer", "100", "100", true},
		{"negative integer", "-7", "-7", true},
		{"terminating", "3/2", "1.5", true},
		{"terminating quarter", "1/4", "0.25", true},
		{"negative terminating", "-1/8", "-0.125", true},
		{"power of two", "1/1024", "0.0009765625", true},
		{"longest exact decimal", "1/1000000000000000000000000", "0.000000000000000000000001", true},
		{"huge denominator uses exponent", "1/10000000000000000000000000000000000000000", "1e-40", true},
		{"huge integer uses exponent", "1e+30", "1e+30", true},
		{"non-terminating third", "1/3", "0.333333333333333", false},
		{"non-terminating sevenths", "22/7", "3.14285714285714", false},
		{"non-terminating sixth", "1/6", "0.166666666666667", false},
		{"non-terminating huge", "1000000000000000000000000000000/3", "3.33333333333333e+29", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, exact := formatRat(ratFromString(t, tt.rat))
			if got != tt.want {
				t.Errorf("formatRat(%s) = %q, want %q", tt.rat, got, tt.want)
			}
			if exact != tt.exact {
				t.Errorf("formatRat(%s) exact = %v, want %v", tt.rat, exact, tt.exact)
			}
			if exact {
				if back, ok := new(big.Rat).SetString(got); !ok || back.Cmp(ratFromString(t, tt.rat)) != 0 {
					t.Errorf("formatRat(%s) = %q is not exact despite exact=true", tt.rat, got)
				}
			}
		})
	}
}

func TestFormatRatIsBounded(t *testing.T) {
	// Values with huge exponents must not produce huge strings: the UI renders
	// the result synchronously, so a multi-kilobyte number would be unusable.
	for _, r := range []string{"1/1000000", "1/100000000000000000000000000000000", "100000000000000000000000000000000/3"} {
		rat := ratFromString(t, r)
		rat.Inv(rat) // flip so that the small side is the denominator as well
		for _, v := range []*big.Rat{rat, ratFromString(t, r)} {
			got, _ := formatRat(v)
			if len(got) > 40 {
				t.Errorf("formatRat(%s) returned %d characters: %q", v, len(got), got)
			}
		}
	}
}

func TestTerminatingDecimalPlaces(t *testing.T) {
	tests := []struct {
		den    string
		places int
		ok     bool
	}{
		{"1", 0, true},
		{"2", 1, true},
		{"4", 2, true},
		{"5", 1, true},
		{"8", 3, true},
		{"10", 1, true},
		{"25", 2, true},
		{"1000", 3, true},
		{"-8", 3, true},
		{"160", 5, true}, // 2^5 * 5
		{"1000000000000000000000000", maxExactDigits, true},
		{"10000000000000000000000000", 0, false}, // 10^25, over the limit
		{"8388608", 23, true},                    // 2^23
		{"16777216", 24, true},                   // 2^24, exactly at the limit
		{"33554432", 0, false},                   // 2^25, over the limit
		{"95367431640625", 20, true},             // 5^20
		{"298023223876953125", 0, false},         // 5^25, over the limit
		{"0", 0, false},
		{"3", 0, false},
		{"6", 0, false},
		{"7", 0, false},
		{"12", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.den, func(t *testing.T) {
			den, ok := new(big.Int).SetString(tt.den, 10)
			if !ok {
				t.Fatalf("invalid denominator %q in test", tt.den)
			}
			places, ok := terminatingDecimalPlaces(den)
			if ok != tt.ok {
				t.Fatalf("terminatingDecimalPlaces(%s) ok = %v, want %v", tt.den, ok, tt.ok)
			}
			if ok && places != tt.places {
				t.Errorf("terminatingDecimalPlaces(%s) places = %d, want %d", tt.den, places, tt.places)
			}
		})
	}
}

func TestConvertValue(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		from      string
		to        string
		wantValue string
		wantFrom  string
		wantTo    string
		exact     bool
	}{
		{"meters to centimeters", "1", "m", "cm", "100", "m", "cm", true},
		{"kilometers to meters", "1.5", "km", "m", "1500", "km", "m", true},
		{"comma decimal litres", "2,5", "L", "mL", "2500", "L", "mL", true},
		{"fraction of an hour", "1/3", "h", "min", "20", "h", "min", true},
		{"scientific notation", "1e-3", "m", "mm", "1", "m", "mm", true},
		{"celsius to fahrenheit", "100", "Cel", "[degF]", "212", "Cel", "[degF]", true},
		{"negative fahrenheit", "-40", "Cel", "[degF]", "-40", "Cel", "[degF]", true},
		{"units are trimmed", "1", "  m ", "cm\t", "100", "m", "cm", true},
		{"rounding is marked approximate", "1", "kg", "[lb_av]", "2.20462262184878", "kg", "[lb_av]", false},
		{"identical units", "7", "m", "m", "7", "m", "m", true},
		{"zero", "0", "m", "cm", "0", "m", "cm", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := convertValue(tt.value, tt.from, tt.to)
			if !res.OK {
				t.Fatalf("convertValue(%q, %q, %q) failed: %s", tt.value, tt.from, tt.to, res.Error)
			}
			if res.Value != tt.wantValue {
				t.Errorf("Value = %q, want %q", res.Value, tt.wantValue)
			}
			if res.From != tt.wantFrom || res.To != tt.wantTo {
				t.Errorf("units = %q -> %q, want %q -> %q", res.From, res.To, tt.wantFrom, tt.wantTo)
			}
			if res.Exact != tt.exact {
				t.Errorf("Exact = %v, want %v", res.Exact, tt.exact)
			}
		})
	}
}

func TestConvertValueHugeExponents(t *testing.T) {
	// A single keystroke must never block the page or produce a gigantic
	// string, no matter how large the exponent is.
	for _, value := range []string{"1e-1000", "1e-1200", "1e1000"} {
		res := convertValue(value, "m", "m")
		if !res.OK {
			t.Fatalf("convertValue(%q) failed: %s", value, res.Error)
		}
		if len(res.Value) > 40 {
			t.Errorf("convertValue(%q) returned %d characters: %q", value, len(res.Value), res.Value)
		}
	}

	// Values beyond the supported magnitude are rejected instead of being
	// formatted by an expensive big.Float division.
	for _, value := range []string{"1e-30000", "1e-100000", "1e-1000000", "1e100000"} {
		res := convertValue(value, "m", "m")
		if res.OK {
			t.Errorf("convertValue(%q) unexpectedly succeeded with %q", value, res.Value)
		}
		if !strings.Contains(res.Error, "too large or too small") {
			t.Errorf("convertValue(%q) error = %q", value, res.Error)
		}
	}
}

func TestConvertValueErrors(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		from      string
		to        string
		wantError string
	}{
		{"empty source", "1", "", "cm", "Source unit is empty"},
		{"empty target", "1", "m", "", "Target unit is empty"},
		{"empty value", "", "m", "cm", "value is empty"},
		{"invalid value", "abc", "m", "cm", `"abc" is not a valid number`},
		{"hex value", "0x10", "m", "cm", "is not a valid number"},
		{"unknown unit", "1", "m", "zzz", "unknown unit"},
		{"invalid source unit", "1", "zzz", "cm", "unknown unit"},
		{"incompatible dimensions", "1", "m", "s", "cannot be converted"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := convertValue(tt.value, tt.from, tt.to)
			if res.OK {
				t.Fatalf("convertValue(%q, %q, %q) unexpectedly succeeded", tt.value, tt.from, tt.to)
			}
			if !strings.Contains(res.Error, tt.wantError) {
				t.Errorf("Error = %q, want it to contain %q", res.Error, tt.wantError)
			}
		})
	}
}

// TestIndexUnitsAreValid guards the suggestions offered by index.html: every
// datalist option and every example chip must be a valid UCUM code that the
// converter understands.
func TestIndexUnitsAreValid(t *testing.T) {
	html, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatalf("reading index.html: %v", err)
	}
	page := string(html)

	optionRE := regexp.MustCompile(`<option value="([^"]*)"`)
	options := optionRE.FindAllStringSubmatch(page, -1)
	if len(options) == 0 {
		t.Fatal("no datalist options found in index.html")
	}
	for _, m := range options {
		if res := validateUnit(m[1]); !res.Valid {
			t.Errorf("index.html offers invalid UCUM unit %q: %s", m[1], res.Reason)
		}
	}

	chipRE := regexp.MustCompile(`class="chip"[^>]*data-value="([^"]*)" data-from="([^"]*)" data-to="([^"]*)"`)
	chips := chipRE.FindAllStringSubmatch(page, -1)
	if len(chips) == 0 {
		t.Fatal("no example chips found in index.html")
	}
	for _, m := range chips {
		if res := convertValue(m[1], m[2], m[3]); !res.OK {
			t.Errorf("index.html chip %q %s -> %s does not convert: %s", m[1], m[2], m[3], res.Error)
		}
	}
}

func BenchmarkFormatRat(b *testing.B) {
	rat, ok := new(big.Rat).SetString("1/3")
	if !ok {
		b.Fatal("bad benchmark fixture")
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		formatRat(rat)
	}
}

func BenchmarkConvertValue(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		convertValue("1", "kg", "[lb_av]")
	}
}
