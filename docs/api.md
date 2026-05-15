# API Notes

The prototype API is intentionally small.

## Representation

The current prototype represents a decimal as:

```text
value = coefficient * 10^-scale
```

For example:

```text
coefficient = 12345
scale       = 2
value       = 123.45
```

This representation is useful for interoperability because SQL, JSON, and many
third-party decimal packages can express values as coefficient plus scale.

## Concrete Type First

The package should primarily expose a concrete `Decimal` type, not a broad
interface for decimal arithmetic.

Decimal semantics depend on precision, scale, rounding, overflow, division
context, and representation rules. A broad interface can make different
implementations look interchangeable even when their behavior differs.

## Interoperability

Interoperability should come from:

- parsing and formatting;
- `encoding.TextMarshaler`;
- `encoding.TextUnmarshaler`;
- coefficient/scale constructors;
- coefficient/scale accessors;
- explicit conversion at package boundaries.

## Division

Division can produce non-terminating decimal results. For that reason, division
should require an explicit `Context`.

The prototype keeps this rule simple:

```go
z, err := x.Quo(y, decimal.Context{
    Precision: 34,
    Rounding:  decimal.ToNearestEven,
})
```

## Rounding

Rounding is explicit and scale-based:

```go
z, err := x.Round(2, decimal.ToNearestEven)
```

The prototype starts with a small set of rounding modes. The exact set should be
reviewed against IEEE 754, database behavior, existing Go APIs, and prior art.

