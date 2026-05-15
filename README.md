# go-decimal-proposal

This repository is an experimental prototype and experience report for a
possible future Go standard library package: `math/decimal`.

It is not a proposal for a built-in decimal type, operator overloading, or a
change to the Go language specification.

## Goal

Go does not have a common standard decimal type for exact base-10 values. This
affects SQL `DECIMAL` / `NUMERIC`, JSON APIs, financial values, tax and rate
calculations, token amounts, validators, ORMs, and public package APIs.

The long-term goal explored here is a standard library package:

```go
import "math/decimal"
```

The immediate goal of this repository is narrower:

- collect an experience report;
- experiment with a small Go-style API;
- document prior art and rejected designs;
- provide runnable tests for parsing, formatting, arithmetic, rounding, and
  interoperability.

## Prototype Status

The prototype package currently lives at:

```go
import "github.com/DuckyProject/go-decimal-proposal/decimal"
```

The implementation uses a `big.Int` coefficient and a base-10 scale because
that keeps API experiments simple:

```text
value = coefficient * 10^-scale
```

This does not mean a future `math/decimal` package must use arbitrary
precision internally. A future standard library implementation may choose a
fixed-size representation, such as decimal128, if that proves to be a better
fit for compatibility, performance, and API stability.

## Non-Goals

- No built-in decimal type.
- No operator overloading.
- No changes to Go constants or the language specification.
- No broad decimal arithmetic interface.
- No attempt to replace all existing third-party decimal packages.

## Documents

- [Proposal draft](docs/proposal.md)
- [Experience report](docs/experience-report.md)
- [API notes](docs/api.md)
- [Prior art](docs/prior-art.md)
- [Rejected ideas](docs/rejected-ideas.md)

## License

This repository uses a BSD-style license, matching the style used by the Go
project. See [LICENSE](LICENSE).
