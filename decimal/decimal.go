// Package decimal is a prototype for a possible future math/decimal package.
//
// This package is experimental. It exists to explore API shape and semantics,
// not to provide a production decimal implementation.
package decimal

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Decimal represents an exact base-10 decimal value.
//
// The current prototype stores values as coefficient * 10^-scale. The
// representation is intentionally unexported so the API can be evaluated
// separately from a future standard library implementation strategy.
type Decimal struct {
	coef  *big.Int
	scale int32
}

// Context controls operations that can require precision and rounding.
type Context struct {
	Precision int
	Rounding  RoundingMode
}

// RoundingMode selects how discarded digits are handled.
type RoundingMode int

const (
	// ToNearestEven rounds to the nearest value, with ties going to the even
	// least significant digit.
	ToNearestEven RoundingMode = iota

	// ToNearestAway rounds to the nearest value, with ties going away from zero.
	ToNearestAway

	// ToZero rounds toward zero.
	ToZero

	// AwayFromZero rounds away from zero.
	AwayFromZero

	// ToNegativeInf rounds toward negative infinity.
	ToNegativeInf

	// ToPositiveInf rounds toward positive infinity.
	ToPositiveInf
)

var (
	// ErrInvalid reports invalid decimal syntax or invalid operation settings.
	ErrInvalid = errors.New("invalid decimal")

	// ErrDivisionByZero reports division by zero.
	ErrDivisionByZero = errors.New("division by zero")
)

// Parse parses a decimal string.
//
// The accepted syntax is a small prototype grammar:
//
//	[+-]? digits [ "." digits ]
//	[+-]? "." digits
//
// Exponents are intentionally left out until the proposal decides whether they
// should be part of the initial API.
func Parse(s string) (Decimal, error) {
	orig := s
	s = strings.TrimSpace(s)
	if s == "" {
		return Decimal{}, fmt.Errorf("%w: empty input", ErrInvalid)
	}

	neg := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		neg = true
		s = s[1:]
	}
	if s == "" {
		return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
	}

	if strings.Count(s, ".") > 1 {
		return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
	}

	var intPart, fracPart string
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart = s[:dot]
		fracPart = s[dot+1:]
	} else {
		intPart = s
	}

	if intPart == "" && fracPart == "" {
		return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
	}
	if intPart != "" && !allDigits(intPart) {
		return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
	}
	if fracPart != "" && !allDigits(fracPart) {
		return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
	}

	digits := intPart + fracPart
	digits = strings.TrimLeft(digits, "0")
	coef := new(big.Int)
	if digits != "" {
		if _, ok := coef.SetString(digits, 10); !ok {
			return Decimal{}, fmt.Errorf("%w: %q", ErrInvalid, orig)
		}
	}
	if neg && coef.Sign() != 0 {
		coef.Neg(coef)
	}

	return Decimal{coef: coef, scale: int32(len(fracPart))}.normalize(), nil
}

// MustParse is like Parse but panics on invalid input.
func MustParse(s string) Decimal {
	d, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

// NewFromInt64 returns a decimal integer.
func NewFromInt64(v int64) Decimal {
	return Decimal{coef: big.NewInt(v)}.normalize()
}

// NewFromCoeffScale constructs a decimal from coefficient and scale.
//
// The value is coefficient * 10^-scale.
func NewFromCoeffScale(coef *big.Int, scale int32) (Decimal, error) {
	if coef == nil {
		return Decimal{}, fmt.Errorf("%w: nil coefficient", ErrInvalid)
	}
	if scale < 0 {
		return Decimal{}, fmt.Errorf("%w: negative scale", ErrInvalid)
	}
	return Decimal{coef: new(big.Int).Set(coef), scale: scale}.normalize(), nil
}

// Coeff returns a copy of d's coefficient.
func (d Decimal) Coeff() *big.Int {
	if d.coef == nil {
		return new(big.Int)
	}
	return new(big.Int).Set(d.coef)
}

// Scale returns d's base-10 scale.
func (d Decimal) Scale() int32 {
	return d.scale
}

// String returns the plain decimal representation of d.
func (d Decimal) String() string {
	d = d.normalize()
	if d.coef.Sign() == 0 {
		if d.scale == 0 {
			return "0"
		}
		return "0." + strings.Repeat("0", int(d.scale))
	}

	neg := d.coef.Sign() < 0
	digits := new(big.Int).Abs(d.coef).String()
	if d.scale > 0 {
		scale := int(d.scale)
		if len(digits) <= scale {
			digits = strings.Repeat("0", scale-len(digits)+1) + digits
		}
		cut := len(digits) - scale
		digits = digits[:cut] + "." + digits[cut:]
	}
	if neg {
		return "-" + digits
	}
	return digits
}

// Sign returns -1, 0, or +1 depending on d's sign.
func (d Decimal) Sign() int {
	return d.Coeff().Sign()
}

// Cmp compares d and x.
func (d Decimal) Cmp(x Decimal) int {
	a, b := align(d.normalize(), x.normalize())
	return a.Cmp(b)
}

// Equal reports whether d and x are numerically equal.
func (d Decimal) Equal(x Decimal) bool {
	return d.Cmp(x) == 0
}

// Add returns d + x.
func (d Decimal) Add(x Decimal) (Decimal, error) {
	d = d.normalize()
	x = x.normalize()
	a, b := align(d, x)
	return Decimal{coef: new(big.Int).Add(a, b), scale: maxScale(d, x)}.normalize(), nil
}

// Sub returns d - x.
func (d Decimal) Sub(x Decimal) (Decimal, error) {
	d = d.normalize()
	x = x.normalize()
	a, b := align(d, x)
	return Decimal{coef: new(big.Int).Sub(a, b), scale: maxScale(d, x)}.normalize(), nil
}

// Mul returns d * x.
func (d Decimal) Mul(x Decimal) (Decimal, error) {
	d = d.normalize()
	x = x.normalize()
	return Decimal{
		coef:  new(big.Int).Mul(d.coef, x.coef),
		scale: d.scale + x.scale,
	}.normalize(), nil
}

// Quo returns d / x using ctx.Precision significant digits.
func (d Decimal) Quo(x Decimal, ctx Context) (Decimal, error) {
	d = d.normalize()
	x = x.normalize()
	if x.coef.Sign() == 0 {
		return Decimal{}, ErrDivisionByZero
	}
	if ctx.Precision <= 0 {
		return Decimal{}, fmt.Errorf("%w: precision must be positive", ErrInvalid)
	}

	// Compute an over-scaled integer quotient, then round back to the requested
	// number of significant digits.
	extraScale := int32(ctx.Precision) + x.scale
	num := new(big.Int).Mul(d.coef, pow10(extraScale))
	den := new(big.Int).Mul(x.coef, pow10(d.scale))
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))

	result := Decimal{coef: q, scale: extraScale}.normalize()
	if r.Sign() == 0 {
		return result.roundToPrecision(ctx.Precision, ctx.Rounding)
	}
	return result.roundToPrecision(ctx.Precision, ctx.Rounding)
}

// Round rounds d to scale digits after the decimal point.
func (d Decimal) Round(scale int32, mode RoundingMode) (Decimal, error) {
	if scale < 0 {
		return Decimal{}, fmt.Errorf("%w: negative scale", ErrInvalid)
	}
	d = d.normalize()
	if d.scale <= scale {
		return d, nil
	}

	drop := d.scale - scale
	divisor := pow10(drop)
	q, r := new(big.Int).QuoRem(d.coef, divisor, new(big.Int))
	if shouldIncrement(d.coef.Sign(), q, r, divisor, mode) {
		if d.coef.Sign() >= 0 {
			q.Add(q, big.NewInt(1))
		} else {
			q.Sub(q, big.NewInt(1))
		}
	}
	return Decimal{coef: q, scale: scale}.normalize(), nil
}

// MarshalText implements encoding.TextMarshaler.
func (d Decimal) MarshalText() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Decimal) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func (d Decimal) roundToPrecision(precision int, mode RoundingMode) (Decimal, error) {
	d = d.normalize()
	if d.coef.Sign() == 0 {
		return d, nil
	}

	digits := len(new(big.Int).Abs(d.coef).String())
	if digits <= precision {
		return d, nil
	}

	drop := int32(digits - precision)
	return d.Round(d.scale-drop, mode)
}

func (d Decimal) normalize() Decimal {
	if d.coef == nil {
		d.coef = new(big.Int)
	}
	d.coef = new(big.Int).Set(d.coef)
	if d.coef.Sign() == 0 {
		d.scale = 0
		return d
	}
	if d.scale < 0 {
		d.coef.Mul(d.coef, pow10(-d.scale))
		d.scale = 0
	}
	ten := big.NewInt(10)
	zero := new(big.Int)
	for d.scale > 0 {
		q, r := new(big.Int).QuoRem(d.coef, ten, new(big.Int))
		if r.Cmp(zero) != 0 {
			break
		}
		d.coef = q
		d.scale--
	}
	return d
}

func align(a, b Decimal) (*big.Int, *big.Int) {
	scale := maxScale(a, b)
	aa := new(big.Int).Set(a.coef)
	bb := new(big.Int).Set(b.coef)
	if a.scale < scale {
		aa.Mul(aa, pow10(scale-a.scale))
	}
	if b.scale < scale {
		bb.Mul(bb, pow10(scale-b.scale))
	}
	return aa, bb
}

func maxScale(a, b Decimal) int32 {
	if a.scale > b.scale {
		return a.scale
	}
	return b.scale
}

func shouldIncrement(sign int, q, r, divisor *big.Int, mode RoundingMode) bool {
	if r.Sign() == 0 {
		return false
	}

	absR := new(big.Int).Abs(r)
	switch mode {
	case ToZero:
		return false
	case AwayFromZero:
		return true
	case ToPositiveInf:
		return sign > 0
	case ToNegativeInf:
		return sign < 0
	case ToNearestAway, ToNearestEven:
		twice := new(big.Int).Mul(absR, big.NewInt(2))
		cmp := twice.Cmp(divisor)
		if cmp > 0 {
			return true
		}
		if cmp < 0 {
			return false
		}
		if mode == ToNearestAway {
			return true
		}
		return q.Bit(0) == 1
	default:
		return false
	}
}

func pow10(n int32) *big.Int {
	if n <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
