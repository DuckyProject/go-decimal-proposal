# Rejected Ideas

This document records design directions rejected by the prototype. Rejection
here means "not part of the current proposal shape", not necessarily "bad in all
contexts".

## Built-in Decimal Type

Rejected for this prototype.

A built-in decimal type would require language changes, constant semantics,
operator support, generic constraint decisions, and a much larger compatibility
discussion.

The goal here is a standard library package, not a language change.

## Operator Overloading

Rejected.

Go does not support user-defined operator overloading. This proposal should not
depend on adding it.

## Broad Decimal Arithmetic Interface

Rejected for now.

Decimal behavior depends on precision, scale, rounding, overflow, trailing zero
preservation, and division context. A broad arithmetic interface would not
guarantee semantic interoperability.

The prototype instead focuses on a concrete `Decimal` type plus conversion,
parsing, formatting, and coefficient/scale accessors.

## float64 Compatibility as a Primary Goal

Rejected.

The package may eventually provide explicit conversions to and from binary
floating-point values, but `float64` compatibility is not the main purpose. The
main purpose is exact decimal values and decimal interoperability.

