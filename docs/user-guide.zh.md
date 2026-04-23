# 用户指南（中文）

本指南展示 `github.com/exc-works/bigint` 的常见用法。

## 1. 安装

```bash
go get github.com/exc-works/bigint
```

## 2. 创建 BigInt

可信字面量可以直接使用构造函数：

```go
amount := bigint.NewFromInt64(1000)
limit := bigint.MustNewFromString("1000000000000000000")
```

外部输入建议使用 `NewFromString` 并处理失败：

```go
v, ok := bigint.NewFromString(input)
if !ok {
	return fmt.Errorf("invalid integer: %q", input)
}
```

支持的字符串格式：

- 十进制：`123`、`-123`
- 十六进制：`0x7b`、`0X7B`
- 二进制：`0b1111011`、`0B1111011`

## 3. 值语义

算术方法会返回新值，不会修改接收者：

```go
x := bigint.NewFromInt(10)
y := x.Add(bigint.NewFromInt(5))

fmt.Println(x.String()) // 10
fmt.Println(y.String()) // 15
```

`BigInt()` 会返回底层 `math/big.Int` 的副本：

```go
x := bigint.NewFromInt(10)
raw := x.BigInt()
raw.SetInt64(99)

fmt.Println(x.String()) // 10
```

## 4. 基础运算

```go
a := bigint.NewFromInt(12)
b := bigint.NewFromInt(5)

fmt.Println(a.Add(b)) // 17
fmt.Println(a.Sub(b)) // 7
fmt.Println(a.Mul(b)) // 60
fmt.Println(a.Mod(b)) // 2
```

其他工具方法：

```go
fmt.Println(bigint.NewFromInt(2).Power(10))     // 1024
fmt.Println(bigint.NewFromInt(16).Sqrt())       // 4
fmt.Println(bigint.NewFromInt(1).ShiftLeft(8))  // 256
```

## 5. 除法舍入

整数除法需要明确舍入模式，除非使用 `QuoDown`。

```go
x := bigint.NewFromInt(5)
y := bigint.NewFromInt(2)

fmt.Println(x.Quo(y, bigint.RoundDown))    // 2
fmt.Println(x.Quo(y, bigint.RoundUp))      // 3
fmt.Println(x.Quo(y, bigint.RoundCeiling)) // 3
```

负数场景：

```go
x := bigint.NewFromInt(-5)
y := bigint.NewFromInt(2)

fmt.Println(x.Quo(y, bigint.RoundDown))    // -2
fmt.Println(x.Quo(y, bigint.RoundUp))      // -3
fmt.Println(x.Quo(y, bigint.RoundCeiling)) // -2
```

`RoundUnnecessary` 用于断言整除：

```go
fmt.Println(bigint.NewFromInt(10).Quo(bigint.NewFromInt(2), bigint.RoundUnnecessary)) // 5
```

如果余数不为 0，该模式会 panic。

## 6. 比较

```go
a := bigint.NewFromInt(10)
b := bigint.NewFromInt(20)

fmt.Println(a.Cmp(b))        // -1
fmt.Println(a.LT(b))         // true
fmt.Println(b.GTE(a))        // true
fmt.Println(bigint.Max(a, b)) // 20
```

## 7. JSON、YAML、二进制与 SQL

### JSON

`BigInt` 会编码为 JSON 字符串，避免 JavaScript 等 JSON 使用方丢失大整数精度：

```go
type Balance struct {
	Amount bigint.BigInt `json:"amount"`
}

b := Balance{Amount: bigint.MustNewFromString("9007199254740993")}
data, _ := json.Marshal(b)
fmt.Println(string(data)) // {"amount":"9007199254740993"}
```

`UnmarshalJSON` 同时接受字符串和原始数字。

### YAML

`MarshalYAML` 返回字符串形式。

### 二进制 / protobuf

`MarshalBinary` 和 `UnmarshalBinary` 使用 `math/big.Int` 的 gob 编码。
包内还提供 `Marshal`、`MarshalTo`、`Unmarshal`、`Size`，用于 gogo protobuf
custom type 集成。

### SQL

`BigInt` 实现了 `driver.Valuer` 和 `sql.Scanner`。

`Scan` 支持：

- `nil`
- `int64`
- `uint64`
- `string`
- `[]byte`

## 8. 并发

由构造函数和算术方法产生的值，可以安全地并发读取。`Scan`、`UnmarshalJSON`、
`UnmarshalBinary` 等指针接收者方法会修改接收者；如果同一个 `*BigInt` 被多个
goroutine 共享，需要调用方自行同步。

## 9. 常见坑点

1. 零值是未初始化状态。需要数字 0 时请使用 `bigint.Zero` 或
   `bigint.NewFromInt(0)`。
2. `MustNewFromString` 解析失败会 panic。
3. `RoundUnnecessary` 在除不尽时会 panic。
4. `RoundHalfUp`、`RoundHalfDown`、`RoundHalfEven` 已定义，但当前整数除法
   尚未实现这些模式。
5. `NewFromBigInt` 会包装传入的指针。除非明确需要共享状态，否则构造后不要再
   修改该 `*big.Int`。

## 10. 推荐实践

1. 对不可信输入统一使用 `NewFromString`。
2. 在业务逻辑中显式指定除法舍入模式。
3. 对外部 API 输出大整数时使用字符串编码。
4. 需要传给接收 `*big.Int` 的 API 时，用 `BigInt()` 获取副本。
5. 在公开结构体中优先使用 `bigint.Zero`、`bigint.One`、`bigint.Ten`，不要依赖
   未初始化零值。

