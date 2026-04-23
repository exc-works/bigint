package bigint_test

import (
	"encoding/json"
	"fmt"

	"github.com/exc-works/bigint"
)

func ExampleBigInt_arithmetic() {
	a := bigint.MustNewFromString("12345678901234567890")
	b := bigint.NewFromInt64(10)

	sum := a.Add(b)
	quotient := sum.Quo(bigint.NewFromInt(3), bigint.RoundDown)

	fmt.Println(a)
	fmt.Println(sum)
	fmt.Println(quotient)

	// Output:
	// 12345678901234567890
	// 12345678901234567900
	// 4115226300411522633
}

func ExampleBigInt_rounding() {
	x := bigint.NewFromInt(-5)
	y := bigint.NewFromInt(2)

	fmt.Println(x.Quo(y, bigint.RoundDown))
	fmt.Println(x.Quo(y, bigint.RoundUp))
	fmt.Println(x.Quo(y, bigint.RoundCeiling))

	// Output:
	// -2
	// -3
	// -2
}

func ExampleBigInt_MarshalJSON() {
	type Balance struct {
		Amount bigint.BigInt `json:"amount"`
	}

	b := Balance{Amount: bigint.MustNewFromString("9007199254740993")}
	data, _ := json.Marshal(b)

	fmt.Println(string(data))

	// Output:
	// {"amount":"9007199254740993"}
}
