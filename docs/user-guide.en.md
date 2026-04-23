# User Guide (English)

This guide shows practical usage patterns for `github.com/exc-works/bigint`.

## 1. Installation

```bash
go get github.com/exc-works/bigint
```

## 2. Create BigInt Values

Use constructors for trusted literals:

```go
amount := bigint.NewFromInt64(1000)
limit := bigint.MustNewFromString("1000000000000000000")
```

Use `NewFromString` when input can be invalid:

```go
v, ok := bigint.NewFromString(input)
if !ok {
	return fmt.Errorf("invalid integer: %q", input)
}
```

Supported string formats:

- decimal: `123`, `-123`
- hexadecimal: `0x7b`, `0X7B`
- binary: `0b1111011`, `0B1111011`

## 3. Value Semantics

Arithmetic methods return new values and do not mutate the receiver:

```go
x := bigint.NewFromInt(10)
y := x.Add(bigint.NewFromInt(5))

fmt.Println(x.String()) // 10
fmt.Println(y.String()) // 15
```

`BigInt()` returns a defensive copy:

```go
x := bigint.NewFromInt(10)
raw := x.BigInt()
raw.SetInt64(99)

fmt.Println(x.String()) // 10
```

## 4. Basic Arithmetic

```go
a := bigint.NewFromInt(12)
b := bigint.NewFromInt(5)

fmt.Println(a.Add(b)) // 17
fmt.Println(a.Sub(b)) // 7
fmt.Println(a.Mul(b)) // 60
fmt.Println(a.Mod(b)) // 2
```

Utility methods:

```go
fmt.Println(bigint.NewFromInt(2).Power(10)) // 1024
fmt.Println(bigint.NewFromInt(16).Sqrt())   // 4
fmt.Println(bigint.NewFromInt(1).ShiftLeft(8)) // 256
```

## 5. Division Rounding

Integer division requires an explicit rounding mode unless you use `QuoDown`.

```go
x := bigint.NewFromInt(5)
y := bigint.NewFromInt(2)

fmt.Println(x.Quo(y, bigint.RoundDown))    // 2
fmt.Println(x.Quo(y, bigint.RoundUp))      // 3
fmt.Println(x.Quo(y, bigint.RoundCeiling)) // 3
```

For negative values:

```go
x := bigint.NewFromInt(-5)
y := bigint.NewFromInt(2)

fmt.Println(x.Quo(y, bigint.RoundDown))    // -2
fmt.Println(x.Quo(y, bigint.RoundUp))      // -3
fmt.Println(x.Quo(y, bigint.RoundCeiling)) // -2
```

`RoundUnnecessary` asserts exact division:

```go
fmt.Println(bigint.NewFromInt(10).Quo(bigint.NewFromInt(2), bigint.RoundUnnecessary)) // 5
```

It panics when the remainder is non-zero.

## 6. Comparison

```go
a := bigint.NewFromInt(10)
b := bigint.NewFromInt(20)

fmt.Println(a.Cmp(b))   // -1
fmt.Println(a.LT(b))    // true
fmt.Println(b.GTE(a))   // true
fmt.Println(bigint.Max(a, b)) // 20
```

## 7. JSON, YAML, Binary, and SQL

### JSON

`BigInt` marshals as a JSON string to avoid precision loss in JavaScript and
other JSON consumers:

```go
type Balance struct {
	Amount bigint.BigInt `json:"amount"`
}

b := Balance{Amount: bigint.MustNewFromString("9007199254740993")}
data, _ := json.Marshal(b)
fmt.Println(string(data)) // {"amount":"9007199254740993"}
```

`UnmarshalJSON` accepts both quoted strings and raw numbers.

### YAML

`MarshalYAML` returns the string form.

### Binary / protobuf

`MarshalBinary` and `UnmarshalBinary` use `math/big.Int` gob encoding. The
package also exposes `Marshal`, `MarshalTo`, `Unmarshal`, and `Size` for
gogo protobuf custom type integrations.

### SQL

`BigInt` implements `driver.Valuer` and `sql.Scanner`.

`Scan` accepts:

- `nil`
- `int64`
- `uint64`
- `string`
- `[]byte`

## 8. Concurrency

Constructor-produced values and arithmetic results are safe for concurrent read
access. Pointer receiver methods such as `Scan`, `UnmarshalJSON`, and
`UnmarshalBinary` mutate the receiver and need external synchronization when
shared.

## 9. Common Pitfalls

1. The zero value is uninitialized. Use `bigint.Zero` or `bigint.NewFromInt(0)`
   when you need numeric zero.
2. `MustNewFromString` panics on invalid input.
3. `RoundUnnecessary` panics if division has a remainder.
4. `RoundHalfUp`, `RoundHalfDown`, and `RoundHalfEven` are defined but not
   implemented by integer division.
5. `NewFromBigInt` wraps the supplied pointer. Avoid mutating that pointer after
   construction unless shared state is intentional.

## 10. Recommended Patterns

1. Parse untrusted input with `NewFromString`.
2. Keep division rounding explicit in business logic.
3. Marshal large integers as strings in external APIs.
4. Use `BigInt()` when you need to pass a copy to APIs that require
   `*big.Int`.
5. Prefer `bigint.Zero`, `bigint.One`, and `bigint.Ten` over uninitialized
   zero values in public structs.

