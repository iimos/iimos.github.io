package main

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/iimos/ucum"
)

// conv is a shared converter with an internal parse cache.
var conv = ucum.NewConverter()

// maxExactDigits is the maximum number of significant digits formatRat is
// willing to print. Long exact values (e.g. 1e-100000) are rendered in
// scientific notation instead, so that a single keystroke can never produce a
// multi-kilobyte string or a long computation.
const maxExactDigits = 24

// maxExactBits is the equivalent of maxExactDigits in bits (24 * log2(10)).
const maxExactBits = 80

// maxValueBits limits the size of user supplied numbers to roughly 1200
// decimal digits. Bigger values are meaningless for a unit converter, and
// formatting them (big.Float division by a huge denominator) can block the page
// for seconds or minutes.
const maxValueBits = 4096

// numberReplacer removes characters that are used as visual separators in
// numbers: spaces, non-breaking spaces and apostrophes.
var numberReplacer = strings.NewReplacer(" ", "", "\u00a0", "", "'", "")

// validationResult is the outcome of validating a UCUM unit expression.
type validationResult struct {
	Valid  bool
	Reason string
}

// conversionResult is the outcome of converting a value between two units.
// When OK is false, Error describes the problem and the remaining fields are
// empty.
type conversionResult struct {
	OK    bool
	Value string
	From  string
	To    string
	Exact bool
	Error string
}

// validateUnit reports whether text is a valid UCUM unit expression.
func validateUnit(text string) validationResult {
	if _, err := ucum.Parse([]byte(strings.TrimSpace(text))); err != nil {
		return validationResult{Valid: false, Reason: err.Error()}
	}
	return validationResult{Valid: true, Reason: "UCUM is valid"}
}

// convertValue converts valueText from the "from" unit to the "to" unit.
func convertValue(valueText, from, to string) conversionResult {
	from = strings.TrimSpace(from)
	to = strings.TrimSpace(to)

	if from == "" {
		return conversionResult{Error: "Source unit is empty"}
	}
	if to == "" {
		return conversionResult{Error: "Target unit is empty"}
	}

	value, err := parseNumber(valueText)
	if err != nil {
		return conversionResult{Error: err.Error()}
	}

	result, err := conv.ConvBigRat(value, from, to)
	if err != nil {
		return conversionResult{Error: err.Error()}
	}

	text, exact := formatRat(result)

	return conversionResult{
		OK:    true,
		Value: text,
		From:  from,
		To:    to,
		Exact: exact,
	}
}

// parseNumber parses a user supplied number. It accepts plain integers,
// decimals, scientific notation and fractions like "3/4". A comma is treated
// as a decimal separator and spaces (including non-breaking ones) are ignored,
// so both "1.5" and "1,5" mean one and a half.
func parseNumber(s string) (*big.Rat, error) {
	s = strings.TrimSpace(s)
	s = numberReplacer.Replace(s)

	if s == "" {
		return nil, fmt.Errorf("value is empty")
	}

	// Comma as decimal separator: "1,5" -> "1.5". A repeated comma is left as
	// is so that the parser reports a meaningful error.
	if strings.Count(s, ",") == 1 && !strings.Contains(s, ".") && !strings.Contains(s, "/") {
		s = strings.Replace(s, ",", ".", 1)
	}

	// big.Rat.SetString also accepts Go literal syntax such as 0x10, 0b101 or
	// 1_000, which makes no sense in a unit converter.
	if strings.IndexFunc(s, func(r rune) bool { return !numberRune(r) }) >= 0 {
		return nil, fmt.Errorf("%q is not a valid number", s)
	}

	r := new(big.Rat)
	if _, ok := r.SetString(s); !ok {
		return nil, fmt.Errorf("%q is not a valid number", s)
	}
	if r.Num().BitLen() > maxValueBits || r.Denom().BitLen() > maxValueBits {
		return nil, fmt.Errorf("number is too large or too small")
	}
	return r, nil
}

// numberRune reports whether r may appear in a user supplied number:
// decimal digits, a decimal point, a fraction slash, an exponent and signs.
func numberRune(r rune) bool {
	return (r >= '0' && r <= '9') || r == '.' || r == '/' || r == 'e' || r == 'E' || r == '+' || r == '-'
}

// formatRat renders a rational as a decimal string. Short terminating decimals
// are rendered exactly; anything else is rounded to 15 significant digits. The
// second return value reports whether the rendered text represents the value
// exactly.
func formatRat(r *big.Rat) (string, bool) {
	if r.Sign() == 0 {
		return "0", true
	}

	if r.Num().BitLen() <= maxExactBits {
		if r.IsInt() {
			return r.Num().String(), true
		}
		if places, ok := terminatingDecimalPlaces(r.Denom()); ok {
			s := r.FloatString(places)
			s = strings.TrimRight(s, "0")
			s = strings.TrimRight(s, ".")
			return s, true
		}
	}

	// Non-terminating or very long fractions (e.g. 1/3, 1e-100000): keep 15
	// significant digits. Even when the value had to be rounded this way, the
	// short text can still be exact (1e-100000 -> "1e-100000").
	s := new(big.Float).SetPrec(256).SetRat(r).Text('g', 15)
	if back, ok := new(big.Rat).SetString(s); ok && back.Cmp(r) == 0 {
		return s, true
	}
	return s, false
}

// terminatingDecimalPlaces reports how many digits after the decimal point are
// needed to represent 1/den exactly. ok is false when the decimal
// representation does not terminate or needs more than maxExactDigits digits.
func terminatingDecimalPlaces(den *big.Int) (int, bool) {
	d := new(big.Int).Abs(den)
	if d.Sign() == 0 {
		return 0, false
	}

	// The number of factors of two is just the number of trailing zero bits.
	twos := int(d.TrailingZeroBits())
	if twos > maxExactDigits {
		return 0, false
	}
	d.Rsh(d, uint(twos))

	one := big.NewInt(1)
	five := big.NewInt(5)
	fives := 0
	for d.Cmp(one) != 0 {
		if fives >= maxExactDigits {
			return 0, false
		}
		q, rem := new(big.Int).QuoRem(d, five, new(big.Int))
		if rem.Sign() != 0 {
			return 0, false
		}
		d = q
		fives++
	}

	if twos > fives {
		return twos, true
	}
	return fives, true
}
