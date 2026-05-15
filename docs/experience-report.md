# Experience Report: Decimal Values in Go

Go does not currently provide a standard decimal type for exact base-10 values.

This report tracks cases where that absence affects real Go APIs and package
composition.

## Core Problem

Decimal arithmetic is possible in Go today, but there is no common concrete
decimal type for package boundaries.

Package authors must choose between:

- exposing `float64`;
- exposing strings;
- exposing integer minor units;
- exposing a third-party decimal type;
- exposing `math/big.Rat` or `math/big.Float`;
- defining their own decimal representation.

Each choice works in some contexts and fails in others.

The most important problem is interoperability. When a package chooses a
third-party decimal type, that choice leaks into its public API. Other packages
then need adapters, string conversions, or duplicate implementations.

## Affected Areas

### SQL DECIMAL and NUMERIC

Relational databases commonly expose exact decimal values through `DECIMAL` and
`NUMERIC` columns. Go code using `database/sql`, ORMs, and query builders needs
a stable way to scan, store, compare, serialize, and validate those values.

### JSON APIs

Many APIs encode decimal values as JSON strings to avoid binary floating-point
rounding. A standard decimal type would give clients and servers a shared
target for parsing and formatting those values.

### Financial Values

Integer minor units work well for many money amounts, but not all financial
values are fixed-scale amounts. Rates, tax percentages, exchange rates,
discounts, and intermediate calculations often require decimal values with
explicit scale and rounding behavior.

### Token Amounts

Token values often have asset-specific decimal places. Public APIs may need to
carry both exact values and scale information without committing every package
to a specific third-party decimal dependency.

### Public Package APIs

Libraries that need decimal values in public APIs currently have no standard
type to use. This makes otherwise independent packages difficult to compose.

## Why Existing Alternatives Are Not Enough

### float64

`float64` is fast and widely available, but it cannot exactly represent many
decimal fractions.

### string

Strings preserve decimal text, but they are not numeric values. Every consumer
must parse, validate, compare, and round independently.

### integer minor units

Integer minor units are excellent when a value has a known fixed scale. They are
not general enough for variable-scale decimal values, exchange rates, tax rates,
database `NUMERIC`, or arbitrary API-provided scale.

### third-party decimal packages

Third-party packages are useful and should continue to exist. The problem is
that each public API must choose one concrete third-party type, and that choice
becomes part of the API contract.

### math/big

`math/big.Rat` and `math/big.Float` are powerful numeric types, but they do not
provide a common decimal API for exact base-10 values, scale, rounding, SQL, and
JSON interoperability.

