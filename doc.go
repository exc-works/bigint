// Package bigint provides an immutable-style arbitrary-precision integer type
// built on top of math/big.Int.
//
// BigInt is useful when application code needs deterministic integer
// arithmetic, string-safe JSON encoding, SQL scanning, and binary marshaling
// while keeping the usual API surface free from mutable *big.Int receivers.
//
// # Value Semantics
//
// Arithmetic and inspection methods have value receivers and return new BigInt
// values without mutating the receiver. Examples include Add, Sub, Mul, Quo,
// Mod, Power, Sqrt, Cmp, Sign, String, MarshalJSON, and MarshalBinary.
//
// Methods with pointer receivers mutate the receiver and require external
// synchronization whenever the same *BigInt may be accessed by more than one
// goroutine. These include Scan, UnmarshalJSON, UnmarshalBinary, and Unmarshal.
//
// # Concurrency
//
// A BigInt value created by a constructor or arithmetic method is safe for
// concurrent read access provided that no goroutine reassigns the variable
// holding it. Accessors that expose math/big values, such as BigInt, return
// defensive copies so callers can mutate the returned *big.Int without changing
// the original value.
//
// # Zero Value
//
// The zero value of BigInt is uninitialized. Use Zero or NewFromInt(0) when a
// real numeric zero is required.
package bigint
