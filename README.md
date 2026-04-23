# bigint

`bigint` provides an immutable-style arbitrary-precision integer type built on
top of Go's `math/big.Int`.

It is intended for applications that need deterministic integer arithmetic,
string-safe JSON encoding, SQL scanning, and protobuf-style binary marshaling
without exposing mutable `*big.Int` values through the normal API.

Import path:

```go
import "github.com/exc-works/bigint"
```

## User Guides

- English User Guide: [docs/user-guide.en.md](docs/user-guide.en.md)
- Chinese User Guide: [docs/user-guide.zh.md](docs/user-guide.zh.md)

## Quick Start

```go
package main

import (
	"fmt"

	"github.com/exc-works/bigint"
)

func main() {
	a := bigint.MustNewFromString("12345678901234567890")
	b := bigint.NewFromInt64(10)

	sum := a.Add(b)
	quotient := sum.Quo(bigint.NewFromInt(3), bigint.RoundDown)

	fmt.Println(a.String())        // 12345678901234567890
	fmt.Println(sum.String())      // 12345678901234567900
	fmt.Println(quotient.String()) // 4115226300411522633
}
```

Common values:

- `bigint.Zero`
- `bigint.One`
- `bigint.Ten`

## Core Design

`BigInt` uses value-style arithmetic:

- methods like `Add`, `Sub`, `Mul`, `Quo`, `Mod`, `Power`, and `Sqrt` return new
  `BigInt` values
- pointer receiver methods (`Unmarshal*`, `Scan`) update the receiver
- `BigInt()` returns a defensive copy of the underlying `math/big.Int`

Example:

```go
a := bigint.MustNewFromString("100")
b := a.Add(bigint.NewFromInt(23))

fmt.Println(a.String()) // 100  (a is unchanged)
fmt.Println(b.String()) // 123
```

## Constructors

- `bigint.NewFromInt(int)`
- `bigint.NewFromInt64(int64)`
- `bigint.NewFromUint(uint)`
- `bigint.NewFromUint64(uint64)`
- `bigint.NewFromBigInt(*big.Int)`
- `bigint.NewFromString(string) (bigint.BigInt, bool)`
- `bigint.MustNewFromString(string)`

`NewFromString` supports:

- decimal strings: `123`, `-123`
- hexadecimal strings with `0x` or `0X` prefix
- binary strings with `0b` or `0B` prefix

`MustNewFromString` panics when parsing fails, so use `NewFromString` for
external input.

## Arithmetic and Rounding

### Arithmetic

- `Add(BigInt)`
- `AddUint64(uint64)`
- `AddInt64(int64)`
- `Sub(BigInt)`
- `Mul(BigInt)`
- `Quo(BigInt, bigint.RoundingMode)`
- `QuoDown(BigInt)`
- `Mod(BigInt)`
- `Power(int64)`
- `Sqrt()`
- `ShiftLeft(uint)`
- `ShiftRight(uint)`

### Rounding Modes

Division supports these rounding modes:

- `bigint.RoundDown` - toward zero
- `bigint.RoundUp` - away from zero
- `bigint.RoundCeiling` - toward positive infinity
- `bigint.RoundUnnecessary` - panics if the quotient has a remainder

The enum also defines `RoundHalfUp`, `RoundHalfDown`, and `RoundHalfEven` for
API compatibility, but integer division currently does not implement those
modes.

### Comparison

- `Cmp(BigInt)`
- `Equal(BigInt)`
- `GT(BigInt)` / `GTE(BigInt)`
- `LT(BigInt)` / `LTE(BigInt)`
- package-level helpers: `bigint.Max`, `bigint.Min`

### Sign and Conversion Helpers

- `Sign()`
- `IsNil()`
- `IsNegative()`
- `IsZero()`
- `IsPositive()`
- `Neg()`
- `Abs()`
- `BitLen()`
- `BigInt() *big.Int`
- `GetInt64() int64`

## Serialization

### String

`String()` implements `fmt.Stringer`. Uninitialized values render as `"<nil>"`.

### JSON

- `MarshalJSON()` encodes initialized values as JSON strings
- `MarshalJSON()` encodes an uninitialized value as `null`
- `UnmarshalJSON()` accepts JSON strings and raw JSON numbers

Example:

```go
type Balance struct {
	Amount bigint.BigInt `json:"amount"`
}
```

### YAML

`MarshalYAML()` returns the string representation.

### Binary / protobuf

- `MarshalBinary()` / `UnmarshalBinary()`
- `Marshal()` / `Unmarshal()`
- `MarshalTo([]byte)`
- `Size()`

Binary encoding delegates to `math/big.Int` gob encoding.

### Database

- `Value()` implements `driver.Valuer`
- `Scan(any)` implements `sql.Scanner`

`Scan` supports `nil`, `int64`, `uint64`, `string`, and `[]byte`.

## Concurrency

Values returned by constructors and arithmetic methods are safe for concurrent
read access as long as the variable itself is not being reassigned.

Pointer receiver methods mutate the receiver and require caller-side
synchronization when a shared `*BigInt` may be accessed concurrently.

`BigInt()` returns a copy, so mutating the returned `*big.Int` does not affect
the original `BigInt`.

## Notes and Pitfalls

- Prefer constructors over the zero value. The zero value is uninitialized, not
  numeric zero.
- `MustNewFromString` panics on invalid input.
- `RoundUnnecessary` panics if division is inexact.
- `Quo` panics on unsupported rounding modes.
- `GetInt64()` mirrors `math/big.Int.Int64()`: if the value does not fit in
  `int64`, the result is undefined.
- `NewFromBigInt` wraps the supplied `*big.Int`; do not mutate that pointer
  afterwards unless you intentionally want shared state.

## Release and Versioning

- Semantic Versioning: <https://semver.org/>
- Changelog format: <https://keepachangelog.com/>
- Changelog file: [CHANGELOG.md](CHANGELOG.md)
- GitHub release trigger: tags matching `v*.*.*`

Example:

```bash
git tag -a v0.1.0 -m "release v0.1.0"
git push origin v0.1.0
```

## License

MIT. See [LICENSE](LICENSE).

