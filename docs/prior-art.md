# Prior Art

This document tracks existing decimal designs and APIs.

## Go Packages

### github.com/shopspring/decimal

Widely used in application code. It provides an approachable API and exact
decimal arithmetic for common business cases.

### github.com/cockroachdb/apd/v3

Arbitrary-precision decimal arithmetic with context, conditions, and a design
influenced by General Decimal Arithmetic. It is powerful and explicit, but more
complex than many application APIs need.

### github.com/ericlagergren/decimal

Decimal arithmetic package with significant attention to performance and
decimal floating-point behavior.

## Standard Libraries and Platforms

### Java BigDecimal

Java's `BigDecimal` is widely used for exact decimal arithmetic. It separates
value from context and requires explicit rounding for some operations.

### .NET decimal

.NET provides a fixed-size decimal value type commonly used for financial and
business values.

### Python decimal

Python's `decimal` package exposes decimal arithmetic with context and rounding
behavior.

### IEEE 754 Decimal Floating Point

IEEE 754 defines decimal floating-point formats and rounding behavior. A Go
standard decimal package should consider where alignment is useful and where a
smaller application-oriented API is preferable.

## Data Systems

### SQL DECIMAL and NUMERIC

SQL databases commonly support exact decimal columns with precision and scale.
Go applications need a stable type for scanning, storing, and exposing those
values.

