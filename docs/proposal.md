# Proposal: math/decimal

This document is a working draft for a possible Go proposal.

## Summary

Add a standard library package, `math/decimal`, for exact decimal values and
decimal arithmetic.

This proposal does not add a built-in decimal type. It does not change the Go
language specification. It does not add operator overloading.

## Motivation

Go lacks a common decimal type for exact base-10 values.

The problem is not that decimal arithmetic is impossible in Go. The problem is
that packages which expose decimal values in public APIs must choose one of
several imperfect representations:

- `float64`, which is not exact for decimal values;
- `string`, which preserves representation but loses numeric behavior;
- integer minor units, which work well for some money values but not for
  general decimal values with variable scale;
- a third-party concrete decimal type, which leaks that dependency into public
  APIs;
- `math/big.Rat` or `math/big.Float`, which do not provide a common decimal
  API for SQL, JSON, and application-level decimal values.

This affects SQL `DECIMAL` / `NUMERIC`, JSON APIs that carry decimal numbers as
strings, financial values, tax and rate calculations, token amounts, validators,
ORMs, testing libraries, and package APIs that need to expose exact decimal
values.

## Goals

- Provide a standard concrete decimal value type.
- Provide exact parsing and formatting for base-10 values.
- Provide comparison, sign inspection, arithmetic, division with explicit
  context, and rounding.
- Provide interoperability through text encoding and coefficient/scale access.
- Keep the API small enough to be reviewed and stabilized.

## Non-Goals

- Add a built-in decimal type.
- Add operator overloading.
- Change Go constants.
- Define a broad interface that all decimal implementations should satisfy.
- Replace specialized arbitrary-precision or high-performance third-party
  decimal packages.

## Staging

Because decimal APIs are difficult to change after standardization, this work
may need to start as an experimental package before being considered for the
standard library.

The long-term goal explored by this repository is `math/decimal`. A staging
path through `golang.org/x/exp/decimal` may be appropriate if the Go proposal
review process prefers real-world API experience before standardization.

## API Sketch

```go
package decimal

import "math/big"

type Decimal struct {
    // unexported
}

type Context struct {
    Precision int
    Rounding  RoundingMode
}

type RoundingMode int

const (
    ToNearestEven RoundingMode = iota
    ToNearestAway
    ToZero
    AwayFromZero
    ToNegativeInf
    ToPositiveInf
)

func Parse(s string) (Decimal, error)
func MustParse(s string) Decimal

func NewFromInt64(v int64) Decimal
func NewFromCoeffScale(coef *big.Int, scale int32) (Decimal, error)

func (d Decimal) Coeff() *big.Int
func (d Decimal) Scale() int32

func (d Decimal) String() string
func (d Decimal) Sign() int
func (d Decimal) Cmp(x Decimal) int
func (d Decimal) Equal(x Decimal) bool

func (d Decimal) Add(x Decimal) (Decimal, error)
func (d Decimal) Sub(x Decimal) (Decimal, error)
func (d Decimal) Mul(x Decimal) (Decimal, error)
func (d Decimal) Quo(x Decimal, ctx Context) (Decimal, error)
func (d Decimal) Round(scale int32, mode RoundingMode) (Decimal, error)

func (d Decimal) MarshalText() ([]byte, error)
func (d *Decimal) UnmarshalText(text []byte) error
```

## Open Questions

- Should the standardized type be arbitrary precision or fixed-size?
- If fixed-size, should the exported type be `Decimal`, `Decimal128`, or both?
- Should trailing zeros be preserved as scale, canonicalized, or configurable?
- Should JSON numbers be accepted, or only JSON strings?
- Should `math/decimal` implement `database/sql.Scanner` and
  `database/sql/driver.Valuer`, or should database adapters live elsewhere?
- What division behavior and context defaults, if any, should exist?

