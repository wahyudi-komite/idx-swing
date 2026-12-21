// Package decimal provides exact fixed-point arithmetic with 4 decimal places
// matching MySQL DECIMAL(18,4) price storage and IDX equity tick-size rules.
//
// Rounding policy:
//   - Parsing strings with more than 4 fractional digits rounds half-away-from-zero.
//   - Multiplication and division round half-away-from-zero to 4 decimal places.
//
// IDX equity tick-size schedule (BEI):
//   - Price < Rp200:               tick = Rp1
//   - Rp200 <= Price < Rp500:      tick = Rp2
//   - Rp500 <= Price < Rp2,000:    tick = Rp5
//   - Rp2,000 <= Price < Rp5,000:  tick = Rp10
//   - Price >= Rp5,000:            tick = Rp25
package decimal

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	// Scale is the number of decimal digits stored by Fixed.
	Scale = 4
	// Factor is 10^Scale.
	Factor int64 = 10_000
)

// Fixed represents an exact decimal number scaled by 10,000 (4 decimal places).
// Range is approximately +/-922 trillion, sufficient for IDX prices and traded values.
type Fixed int64

// Zero is 0.0000.
const Zero Fixed = 0

// FromInt constructs a Fixed value from a whole integer.
func FromInt(v int64) Fixed {
	return Fixed(v * Factor)
}

// FromFloat converts a float64 to Fixed using half-away-from-zero rounding.
func FromFloat(v float64) (Fixed, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, errors.New("decimal: cannot convert NaN or Inf")
	}
	scaled := v * float64(Factor)
	if scaled > float64(math.MaxInt64) || scaled < float64(math.MinInt64) {
		return 0, errors.New("decimal: float overflow")
	}
	return Fixed(math.Round(scaled)), nil
}

// Parse parses a decimal string (e.g. "125", "125.50", "1000000000.25") without float rounding drift.
func Parse(raw string) (Fixed, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, errors.New("decimal: empty string")
	}

	neg := false
	switch s[0] {
	case '-':
		neg = true
		s = s[1:]
	case '+':
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("decimal: invalid number %q", raw)
	}

	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if hasDot && strings.Contains(fracPart, ".") {
		return 0, fmt.Errorf("decimal: multiple decimal points in %q", raw)
	}
	if intPart == "" {
		intPart = "0"
	}

	whole, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || whole < 0 {
		return 0, fmt.Errorf("decimal: invalid integer part in %q", raw)
	}

	var fracVal int64
	roundUp := false
	if hasDot && fracPart != "" {
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] < '0' || fracPart[i] > '9' {
				return 0, fmt.Errorf("decimal: invalid fractional digit in %q", raw)
			}
		}
		if len(fracPart) > Scale {
			if fracPart[Scale] >= '5' {
				roundUp = true
			}
			fracPart = fracPart[:Scale]
		}
		for len(fracPart) < Scale {
			fracPart += "0"
		}
		fracVal, err = strconv.ParseInt(fracPart, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("decimal: invalid fractional part in %q", raw)
		}
	}

	if whole > (math.MaxInt64-fracVal-1)/Factor {
		return 0, fmt.Errorf("decimal: overflow parsing %q", raw)
	}
	total := whole*Factor + fracVal
	if roundUp {
		total++
	}
	if neg {
		total = -total
	}
	return Fixed(total), nil
}

// String formats Fixed with 4 decimal places (suitable for MySQL DECIMAL(18,4)).
func (f Fixed) String() string {
	v := int64(f)
	neg := v < 0
	if neg {
		v = -v
	}
	whole := v / Factor
	frac := v % Factor
	if neg {
		return fmt.Sprintf("-%d.%04d", whole, frac)
	}
	return fmt.Sprintf("%d.%04d", whole, frac)
}

// String2 formats Fixed with 2 decimal places (suitable for MySQL DECIMAL(22,2) traded values).
func (f Fixed) String2() string {
	v := int64(f)
	neg := v < 0
	if neg {
		v = -v
	}
	// Round to 2 decimal places (half-away-from-zero)
	scaled2 := (v + 50) / 100
	whole := scaled2 / 100
	frac := scaled2 % 100
	if neg {
		return fmt.Sprintf("-%d.%02d", whole, frac)
	}
	return fmt.Sprintf("%d.%02d", whole, frac)
}

// Float64 converts Fixed to float64 (for chart display or non-accounting ratios).
func (f Fixed) Float64() float64 {
	return float64(f) / float64(Factor)
}

// IntPart returns the truncated whole integer part of Fixed.
func (f Fixed) IntPart() int64 {
	return int64(f) / Factor
}

// Add returns f + other.
func (f Fixed) Add(other Fixed) Fixed { return f + other }

// Sub returns f - other.
func (f Fixed) Sub(other Fixed) Fixed { return f - other }

// Mul returns f * other rounded half-away-from-zero to 4 decimal places.
func (f Fixed) Mul(other Fixed) Fixed {
	prod := new(big.Int).Mul(big.NewInt(int64(f)), big.NewInt(int64(other)))
	half := big.NewInt(Factor / 2)
	if prod.Sign() < 0 {
		prod.Sub(prod, half)
	} else {
		prod.Add(prod, half)
	}
	prod.Quo(prod, big.NewInt(Factor))
	return Fixed(prod.Int64())
}

// Div returns f / other rounded half-away-from-zero to 4 decimal places.
func (f Fixed) Div(other Fixed) (Fixed, error) {
	if other == 0 {
		return 0, errors.New("decimal: division by zero")
	}
	num := new(big.Int).Mul(big.NewInt(int64(f)), big.NewInt(Factor))
	den := big.NewInt(int64(other))
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	absR2 := new(big.Int).Mul(new(big.Int).Abs(r), big.NewInt(2))
	absDen := new(big.Int).Abs(den)
	if absR2.Cmp(absDen) >= 0 {
		if (f < 0) != (other < 0) {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return Fixed(q.Int64()), nil
}

// Value implements driver.Valuer for database/sql.
func (f Fixed) Value() (driver.Value, error) {
	return f.String(), nil
}

// Scan implements sql.Scanner for database/sql.
func (f *Fixed) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*f = 0
		return nil
	case []byte:
		parsed, err := Parse(string(v))
		if err != nil {
			return err
		}
		*f = parsed
		return nil
	case string:
		parsed, err := Parse(v)
		if err != nil {
			return err
		}
		*f = parsed
		return nil
	case int64:
		*f = FromInt(v)
		return nil
	case float64:
		parsed, err := FromFloat(v)
		if err != nil {
			return err
		}
		*f = parsed
		return nil
	default:
		return fmt.Errorf("decimal: unsupported scan type %T", src)
	}
}

// MarshalJSON encodes Fixed as a decimal string to preserve exact precision.
func (f Fixed) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.String())
}

// UnmarshalJSON decodes either a JSON string or JSON number into Fixed.
func (f *Fixed) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*f = 0
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		parsed, err := Parse(str)
		if err != nil {
			return err
		}
		*f = parsed
		return nil
	}
	parsed, err := Parse(s)
	if err != nil {
		return err
	}
	*f = parsed
	return nil
}

// IDXTickSize returns the official IDX equity tick size for the given price level.
func IDXTickSize(price Fixed) Fixed {
	switch {
	case price < FromInt(200):
		return FromInt(1)
	case price < FromInt(500):
		return FromInt(2)
	case price < FromInt(2000):
		return FromInt(5)
	case price < FromInt(5000):
		return FromInt(10)
	default:
		return FromInt(25)
	}
}

// IsValidIDXTick reports whether price is an exact multiple of the applicable IDX tick size.
func IsValidIDXTick(price Fixed) bool {
	if price <= 0 {
		return false
	}
	tick := IDXTickSize(price)
	return int64(price)%int64(tick) == 0
}

// RoundDownToIDXTick floors price down to the nearest valid IDX tick size (e.g. for Stop Loss).
func RoundDownToIDXTick(price Fixed) Fixed {
	if price <= 0 {
		return 0
	}
	tick := IDXTickSize(price)
	rem := int64(price) % int64(tick)
	rounded := Fixed(int64(price) - rem)
	if rounded <= 0 {
		return tick
	}
	return rounded
}

// RoundUpToIDXTick ceils price up to the nearest valid IDX tick size (e.g. for Take Profit).
func RoundUpToIDXTick(price Fixed) Fixed {
	if price <= 0 {
		return 0
	}
	tick := IDXTickSize(price)
	rem := int64(price) % int64(tick)
	if rem == 0 {
		return price
	}
	rounded := Fixed(int64(price) + (int64(tick) - rem))
	// Re-check if rounding crossed into a higher tick bracket (e.g. 199.5 -> 200, 499 -> 500).
	if nextTick := IDXTickSize(rounded); int64(rounded)%int64(nextTick) != 0 {
		nextRem := int64(rounded) % int64(nextTick)
		rounded = Fixed(int64(rounded) + (int64(nextTick) - nextRem))
	}
	return rounded
}
