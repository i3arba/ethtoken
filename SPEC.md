# ethtoken build spec

This spec answers one question: what do I build for project 4, in what order, and how do I know each piece works? It covers calling a contract by hand (building the calldata bytes yourself and reading the reply), formatting token amounts with any number of decimals, decoding ERC-20 `Transfer` events from logs, generating the same code with abigen, and a command line that shows a token's details, a holder's balance and the transfers in the latest block. Sending transactions (`transfer`, `approve`) is out of scope, and so are watching transfers live and storing them, which is project 5's indexer. NFTs (ERC-721) only appear as a case the code must refuse.

## Project layout

The layout keeps everything you write and test in one package, puts the code abigen writes in another, and leaves the network wiring to `main.go`.

```
ethtoken/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
├── erc20/
│   ├── erc20.abi.json
│   ├── generate.go
│   └── erc20.go          written by abigen, never edited by hand
└── token/
    ├── calldata.go
    ├── calldata_test.go
    ├── units.go
    ├── units_test.go
    ├── transfer.go
    ├── transfer_test.go
    └── abigen_test.go
```

The project does each job twice on purpose. Steps 2 to 4 build calldata, read replies and decode events by hand in `token`, so you see every byte. Step 5 has abigen generate the same functions into `erc20` from the contract's ABI, and a test checks that both agree. `main.go` then uses the generated code for `name`, `symbol`, `decimals` and `totalSupply`, and your own code for `balanceOf` and the `Transfer` logs. The tradeoff is that a real project would pick one way, almost always abigen, and carrying both makes this one bigger than it needs to be.

Variable names in this spec say what they hold (`testCase`, `holder`, `transferLog`) rather than using the one or two letters common in Go code. Four short names stay, as in ethwatch: `err` for an error, `t` for the test handle, `f` for the fuzz handle, and `ctx` for a context.

## Step 1: start the module and call a contract

This step creates the module, reuses your node URL, and makes a contract call with bytes you type yourself.

### 1.1 Start the module

This task creates the module, the same way as in ethwatch.

Run `go mod init github.com/i3arba/ethtoken` in the repo root, add a `main.go` with `package main` and an empty `func main() {}`, and run `go build`. Done when it produces an `ethtoken` binary that does nothing.

### 1.2 Set up the node URL

This task puts your node URL in a `.env` file. This project needs only the `https://` URL, because nothing here follows new blocks.

```bash
cp .env.example .env
```

Open `.env` and replace the placeholder with the `ETH_RPC_URL` value from `../ethwatch/.env`. Then load it and check that git ignores it.

```bash
set -a && source .env && set +a
git check-ignore .env
```

Expect the second command to print `.env`.

### 1.3 Add the libraries

This task adds go-ethereum and your ethkit, both already used in ethwatch.

```bash
go get github.com/ethereum/go-ethereum@v1.17.11
go get github.com/i3arba/ethkit
```

The download is quick this time, since Go keeps a copy of every module version it has fetched before.

### 1.4 Your first contract call

This task calls `decimals()` on the USDC contract with four bytes you type by hand, to show that a contract call is only bytes going in and bytes coming out.

Put this in `main`, with `"context"`, `"fmt"`, `"os"`, `"github.com/ethereum/go-ethereum"`, `"github.com/ethereum/go-ethereum/common"` and `"github.com/ethereum/go-ethereum/ethclient"` imported.

```go
client, err := ethclient.Dial(os.Getenv("ETH_RPC_URL"))
if err != nil {
	fmt.Println(err)
	return
}
usdc := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
call := ethereum.CallMsg{To: &usdc, Data: common.FromHex("0x313ce567")}
returned, err := client.CallContract(context.Background(), call, nil)
fmt.Printf("%x %v\n", returned, err)
```

The import path ends in `go-ethereum`, but the package inside calls itself `ethereum`, so that is the name you type. `CallContract` sends `eth_call`, which runs a function on the node without making a transaction, so it costs no gas and changes nothing. A `CallMsg` holds the call, with `To` as the contract and `Data` as the calldata. `To` is a pointer, which is why it gets `&usdc`, because a `nil` `To` means "deploy a new contract". `0x313ce567` is the selector of `decimals()`, the first four bytes of its Keccak hash, and the `nil` at the end asks for the latest block. `common.FromHex` turns hex text into bytes, and `%x` prints bytes back as hex.

Run `go run .` and expect 64 hex digits ending in `06`, then `<nil>`.

```
0000000000000000000000000000000000000000000000000000000000000006 <nil>
```

That is one 32-byte word holding the number 6, because USDC counts in millionths. Foundry gives the same answer with `cast call 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48 "decimals()" --rpc-url $ETH_RPC_URL`. Leave these lines in place, since step 6 replaces `main` entirely.

## Step 2: calldata by hand

This step builds and tests in eight small tasks the Go version of `abi.encodeWithSelector(IERC20.balanceOf.selector, holder)`, plus the code that reads the reply.

Calldata for a function with fixed-size arguments has a simple shape. It starts with the 4-byte selector, then holds one 32-byte word per argument. An address is 20 bytes, so it sits at the right end of its word with 12 zero bytes on its left, the same way a `uint160` sits in a storage slot. The reply to a function that returns one `uint256` is a single 32-byte word, with the most significant byte first.

### 2.1 The selector

This task computes the four bytes that name a function.

Create `token/calldata.go` with `package token`, importing `"github.com/ethereum/go-ethereum/crypto"`.

```go
// Selector returns the four bytes that name a function in calldata.
func Selector(signature string) []byte {
	return crypto.Keccak256([]byte(signature))[:4]
}
```

This is `bytes4(keccak256("balanceOf(address)"))` in Go. `[]byte(signature)` turns the text into bytes, `crypto.Keccak256` hashes them into 32 bytes, and `[:4]` keeps the first four. In ethkit you built a Keccak hash with `sha3.NewLegacyKeccak256`, and go-ethereum's `crypto` package wraps that same hash in one call.

### 2.2 Test the selector

This task checks the selector against values Foundry computes.

Create `token/calldata_test.go` with `package token` and a `TestSelector` table of two string fields, `signature` and `want`, with one `t.Run` per row named by `testCase.signature`.

| signature | want | Why |
|---|---|---|
| `name()` | `0x06fdde03` | |
| `symbol()` | `0x95d89b41` | |
| `decimals()` | `0x313ce567` | the four bytes you typed in task 1.4 |
| `totalSupply()` | `0x18160ddd` | |
| `balanceOf(address)` | `0x70a08231` | |
| `balanceOf(address holder)` | `0xe883a355` | a parameter name changes the whole hash |

In each row, compute `got := "0x" + common.Bytes2Hex(Selector(testCase.signature))` and fail with `t.Errorf("got %s, want %s", got, testCase.want)` when they differ. `common.Bytes2Hex` writes bytes as lowercase hex with no `0x`, which is why the test adds it.

Run `go test -v ./token`. The last row is the reason the signature must list only types, with no names and no spaces. `cast sig "balanceOf(address holder)"` prints `0x70a08231` because Foundry removes the name for you, while your `Selector` hashes exactly the text it gets.

### 2.3 Encode balanceOf

This task builds the full calldata for `balanceOf(holder)`.

Add this to `calldata.go`, importing `"github.com/ethereum/go-ethereum/common"`.

```go
// EncodeBalanceOf builds the calldata for balanceOf(holder).
func EncodeBalanceOf(holder common.Address) []byte {
	return append(Selector("balanceOf(address)"), common.LeftPadBytes(holder.Bytes(), 32)...)
}
```

`common.Address` is a fixed array of 20 bytes, and `holder.Bytes()` gives them as a slice. `common.LeftPadBytes` adds zero bytes on the left until there are 32. `append` joins the selector and the padded address, and the `...` after the second slice hands its bytes to `append` one by one, since `append` adds single items. The result is 4 + 32 = 36 bytes.

Writing calldata by hand stops being simple once an argument has no fixed size. A `string` or an array is written as a position, then a length, then the content, and that bookkeeping is what step 5 hands to abigen. The tradeoff of the hand-made way is that it only works for fixed-size arguments, and in exchange you see every byte.

### 2.4 Test the encoding

This task checks the exact bytes, and then breaks the padding on purpose.

Add `TestEncodeBalanceOf` to `calldata_test.go`, with three string fields `name`, `holder` and `want`.

| name | holder | want |
|---|---|---|
| zero address | `0x0000000000000000000000000000000000000000` | `70a082310000000000000000000000000000000000000000000000000000000000000000` |
| binance | `0x28C6c06298d514Db089934071355E5743bf21d60` | `70a0823100000000000000000000000028c6c06298d514db089934071355e5743bf21d60` |

In each row, build `got := EncodeBalanceOf(common.HexToAddress(testCase.holder))`, then make two checks. When `len(got) != 36`, fail with `t.Fatalf("got %d bytes, want 36", len(got))`. When `common.Bytes2Hex(got) != testCase.want`, fail with `t.Errorf("got %x, want %s", got, testCase.want)`. You can check the second row with `cast calldata "balanceOf(address)" 0x28C6c06298d514Db089934071355E5743bf21d60`.

Run `go test -v ./token`. Then change `LeftPadBytes` to `RightPadBytes` and run again. The binance row fails with the address glued to the selector and the zeros at the end. A contract reading that calldata would see a different address, or reject the call. Put `LeftPadBytes` back.

### 2.5 Decode the reply

This task reads the one number a call like `balanceOf` returns.

Add this to `calldata.go`, importing `"fmt"` and `"math/big"`.

```go
// DecodeUint256 reads the one 32-byte number a call returned.
func DecodeUint256(returned []byte) (*big.Int, error) {
	if len(returned) != 32 {
		return nil, fmt.Errorf("expected 32 bytes, got %d", len(returned))
	}
	return new(big.Int).SetBytes(returned), nil
}
```

`SetBytes` reads bytes as an unsigned number with the most significant byte first, the same order the ABI uses. The length check matters more than it looks. Calling an address that has no code is not an error on Ethereum. The node replies with zero bytes, the same surprise as a low-level `call` to a wallet address in Solidity succeeding. Without the check, `SetBytes` would turn those zero bytes into the number 0, and a typo in a token address would show a balance of 0 instead of an error.

### 2.6 Test the decoding

This task checks good replies and bad ones, in two tests.

Add `TestDecodeUint256` with three string fields `name`, `returned` and `want`. Turn each reply into bytes with `common.FromHex(testCase.returned)`, fail with `t.Fatalf` on an error, and fail with `t.Errorf` when `got.String() != testCase.want`.

| name | returned | want |
|---|---|---|
| six | `0x0000000000000000000000000000000000000000000000000000000000000006` | `6` |
| one ether | `0x0000000000000000000000000000000000000000000000000de0b6b3a7640000` | `1000000000000000000` |
| max uint256 | `0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff` | `115792089237316195423570985008687907853269984665640564039457584007913129639935` |

Then add `TestDecodeUint256Errors` with two fields, `name` and `returned`. Each row fails with `t.Fatal("expected an error, got nil")` when `err` is `nil`, and calls `t.Log(err)` otherwise.

| name | returned |
|---|---|
| empty | `0x` |
| too short | `0x06` |
| too long | `0x` followed by the six row's 64 digits written twice |

Run `go test -v ./token` and read the three logged messages.

### 2.7 BalanceOf

This task sends the calldata to a contract and decodes the reply, through an interface so a test can play the node.

Add this to `calldata.go`, importing `"context"` and `"github.com/ethereum/go-ethereum"`.

```go
// Caller is anything that can run a read-only call against a contract.
type Caller interface {
	CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error)
}

// BalanceOf asks a token contract for the balance of holder, in the token's smallest unit.
func BalanceOf(ctx context.Context, caller Caller, tokenAddress, holder common.Address) (*big.Int, error)
```

`Caller` works like `HeaderSource` in ethwatch. `*ethclient.Client` has exactly this `CallContract`, the one you used in task 1.4, so `main.go` passes the real client and the test passes a fake. Write the body in three parts.

1. Build `call := ethereum.CallMsg{To: &tokenAddress, Data: EncodeBalanceOf(holder)}`.
2. Send it with `returned, err := caller.CallContract(ctx, call, nil)`, and when that fails, return `nil, fmt.Errorf("calling balanceOf: %w", err)`.
3. Return `DecodeUint256(returned)`, which already returns a number and an error.

`tokenAddress, holder common.Address` declares two parameters of the same type, written once.

### 2.8 Test BalanceOf with a fake caller

This task checks what `BalanceOf` sends and what it does with the reply.

Add this fake to `calldata_test.go`.

```go
// fakeCaller plays a node. It returns the reply and error it holds, and remembers the last call it got.
type fakeCaller struct {
	returned []byte
	err      error
	lastCall ethereum.CallMsg
}

func (fake *fakeCaller) CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	fake.lastCall = call
	return fake.returned, fake.err
}
```

Then write `TestBalanceOf` with no table. Create `tokenAddress := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")` (USDC) and `holder := common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60")` (binance), and a fake that replies with the number 42.

```go
fake := &fakeCaller{returned: common.FromHex("0x000000000000000000000000000000000000000000000000000000000000002a")}
balance, err := BalanceOf(context.Background(), fake, tokenAddress, holder)
```

Fail with `t.Fatalf` on an error, then make four checks, in this order.

1. `balance.String()` is `"42"`, failing with `t.Errorf`.
2. The call has a target, so `fake.lastCall.To` is not `nil`, failing with `t.Fatal`. `To` is a pointer, and check 3 reads through it, which would crash the test on a `nil` pointer, so this check stops the test.
3. The target is the token, so `*fake.lastCall.To == tokenAddress`, failing with `t.Errorf`. The `*` reads the address the pointer points to.
4. The call sent the right bytes, so `common.Bytes2Hex(fake.lastCall.Data)` equals `common.Bytes2Hex(EncodeBalanceOf(holder))`, failing with `t.Errorf`.

Last, write `TestBalanceOfErrors` with two fields, `name string` and `fake *fakeCaller`, and the error checks from task 2.6, importing `"errors"` for the first row. Pass `common.Address{}` for both addresses, which is the zero address.

| name | fake | Expected log |
|---|---|---|
| node error | `&fakeCaller{err: errors.New("node down")}` | `calling balanceOf: node down` |
| not a contract | `&fakeCaller{returned: []byte{}}` | `expected 32 bytes, got 0` |

Run `go test -v ./token`. Done when every test in the package passes.

## Step 3: token amounts

This step writes `FormatUnits`, the Go version of `formatUnits` in ethers or viem, which writes a token amount with any number of decimals, and checks it against your ethkit.

ethkit's `Convert` knows three unit names (wei, gwei and ether), so it covers 0, 9 and 18 decimals. Tokens pick their own: USDC uses 6, WBTC uses 8, DAI uses 18, and `decimals` is a `uint8`, so anything from 0 to 255 is allowed. `FormatUnits` takes the decimals as a number instead of a name. It uses `big.Int` division where ethkit moved digits around as text, and that difference is what makes ethkit a useful second opinion in task 3.3.

### 3.1 FormatUnits

This task writes the function in five parts.

Create `token/units.go` with `package token`, importing `"math/big"` and `"strings"`.

```go
// FormatUnits writes an amount in a token's smallest unit as a decimal number.
func FormatUnits(amount *big.Int, decimals uint8) string
```

1. Compute `scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)`, which is 10 to the power of `decimals`. The `nil` means "no modulus", since `Exp` can also compute powers modulo a number.
2. Divide with `whole, remainder := new(big.Int).QuoRem(amount, scale, new(big.Int))`. `QuoRem` sets its first box to the quotient and its last argument to the remainder, so both get a fresh `big.Int`, following the rule from ethwatch step 2.
3. When `remainder.Sign() == 0`, return `whole.String()`. There is no fraction to show.
4. Pad the remainder with zeros on the left, so it has exactly `decimals` digits. `fraction := remainder.String()`, then `fraction = strings.Repeat("0", int(decimals)-len(fraction)) + fraction`. For 1 with 6 decimals, the remainder is `1` and the fraction becomes `000001`.
5. Return `whole.String() + "." + strings.TrimRight(fraction, "0")`, which drops trailing zeros, so `500000` becomes `5`.

Part 3 must come before part 4. With 0 decimals the remainder is always 0, whose text `0` is one digit long, so part 4 would ask `strings.Repeat` for -1 zeros, and Go stops the program with `negative Repeat count`.

ERC-20 amounts are `uint256`, so they are never negative, and `FormatUnits` does not handle a minus sign. The tradeoff is a wrong answer if someone passes a negative number, which no token can produce.

### 3.2 Test FormatUnits

This task checks the answer and that the input comes out untouched, the same two checks as `TestTransferCost` in ethwatch.

Create `token/units_test.go` with a table of `amount string`, `decimals uint8` and `want string`, and name each `t.Run` by `testCase.want`.

| amount | decimals | want | Why |
|---|---|---|---|
| `0` | `6` | `0` | |
| `1` | `6` | `0.000001` | needs the padding from part 4 |
| `1500000` | `6` | `1.5` | trailing zeros dropped |
| `1000000` | `6` | `1` | no fraction at all |
| `123456789` | `6` | `123.456789` | |
| `1` | `18` | `0.000000000000000001` | 1 wei |
| `42` | `0` | `42` | the part 3 case |
| `115792089237316195423570985008687907853269984665640564039457584007913129639935` | `18` | `115792089237316195423570985008687907853269984665640564039457.584007913129639935` | the largest uint256 |

In each row, build `amount, _ := new(big.Int).SetString(testCase.amount, 10)` and call `got := FormatUnits(amount, testCase.decimals)`. Fail with `t.Errorf` when `got != testCase.want`, and with `t.Errorf("input changed to %s", amount)` when `amount.String() != testCase.amount`. Run `go test -v ./token`.

### 3.3 Fuzz FormatUnits

This task adds a fuzz test that checks `FormatUnits` against ethkit, and it first works out the property the test checks.

#### What a property is

This part recalls what a fuzz test checks, which ethquery task 2.7 explains in full.

A property is a statement that holds for every input, and a fuzz test checks it against thousands of inputs the fuzzer picks. Most properties have one of three shapes: a round trip (do something, undo it, get the start back), a second opinion (a trusted other way of getting the answer must agree), or never changes (some part of the input comes out untouched). This task uses the second opinion, which ethwatch did not.

#### The property in this task

This part states the property for `FormatUnits` and argues why it has to be true.

The property is this: for any amount that fits in a `uint64`, and for 0, 9 or 18 decimals, `FormatUnits` gives exactly the same text as ethkit's `Convert` from wei to wei, gwei or ether.

It holds because both functions answer the same question, how to write a whole number of the smallest unit in a bigger unit. ethkit moves the decimal point as text, while `FormatUnits` divides by a power of ten, so the two share no code that could hide the same mistake. ethkit is also the trusted side here, since its own fuzz test checked it in project 1.

The property catches any slip in parts 2 to 5 of task 3.1: a missing or short padding, trimming the wrong end, or a scale off by one power of ten. Each of those changes the text for some amounts with 9 or 18 decimals.

It misses three things.

| Blind spot | Why the fuzzer never reaches it | Covered by |
|---|---|---|
| decimals other than 0, 9 and 18 | ethkit has no unit name for them | the 6 decimals rows in task 3.2 |
| amounts above `uint64` | the fuzzer only generates `uint64` | the largest uint256 row in task 3.2 |
| the input staying untouched | the check is not part of this property | the second check in task 3.2 |

#### Write it

This part turns the property into code.

```go
func FuzzFormatUnits(f *testing.F) {
	f.Add(uint64(1500000000000000000), uint8(2))
	f.Fuzz(func(t *testing.T, amount uint64, unitIndex uint8) {
		unitNames := []string{"wei", "gwei", "ether"}
		unitDecimals := []uint8{0, 9, 18}
		index := int(unitIndex) % len(unitNames)

		got := FormatUnits(new(big.Int).SetUint64(amount), unitDecimals[index])
		// your checks go here
	})
}
```

Import `"github.com/i3arba/ethkit/units"`. The fuzzer picks two numbers per run. `amount` is the amount, and `unitIndex` picks the unit. The fuzzer can choose any `unitIndex` from 0 to 255, and `% len(unitNames)` folds it into 0, 1 or 2, so every value picks one of the three units. The seed is 1.5 ether. Write the property as two checks.

1. Get the second opinion with `want, err := units.Convert(new(big.Int).SetUint64(amount).String(), "wei", unitNames[index])`, and fail with `t.Fatalf("ethkit failed: %v", err)` when `err` is not `nil`.
2. Fail with `t.Errorf("FormatUnits(%d, %d) = %s, ethkit says %s", amount, unitDecimals[index], got, want)` when `got != want`.

Run `go test -fuzz=FuzzFormatUnits -fuzztime=30s ./token`. Then plant a bug: delete the `strings.Repeat` line in part 4 of `FormatUnits`, and fuzz only this function.

```bash
go test -run FuzzFormatUnits -fuzz=FuzzFormatUnits -fuzztime=30s ./token
```

The seed still passes, because 1.5 ether needs no padding, so this time the fuzzer has to find a failing input on its own. Within a second it reports a line like `FormatUnits(1500000000000000040, 9) = 1500000000.4, ethkit says 1500000000.00000004`, and writes the input to a `token/testdata` folder. Put the line back and delete `token/testdata`, since that bug was planted. Plain `go test ./token` would also have failed, at the `0.000001` row of task 3.2, and the fuzz run shows the fuzzer reaching the same bug without that row.

Done when `go test ./token` passes and 30 seconds of fuzzing finds nothing.

## Step 4: Transfer events

This step decodes ERC-20 `Transfer` events from raw logs in four tasks, and refuses everything else.

When a contract runs `emit Transfer(from, to, value)`, the node stores a log. A log has up to four topics, each a 32-byte word, and a data field. Topic 0 is the Keccak hash of the event's signature. Each `indexed` parameter then gets its own topic, and the parameters that are not indexed are ABI-encoded into the data. In `IERC20`, `from` and `to` are indexed and `value` is not, so a token transfer has three topics and 32 bytes of data. Indexed parameters live in topics so that nodes can filter on them, which is what lets a wallet ask for "every transfer to my address".

### 4.1 The Transfer topic

This task computes topic 0 for `Transfer`, the Go version of `IERC20.Transfer.selector`.

Create `token/transfer.go` with `package token`, importing `"github.com/ethereum/go-ethereum/crypto"`, the same package `Selector` uses in task 2.1.

```go
// TransferTopic is the hash that marks a log as a Transfer event.
var TransferTopic = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))
```

`Keccak256Hash` returns a `common.Hash`, a fixed array of 32 bytes. It is a `var` and not a `const`, because Go only allows `const` for values known without running code, and this one needs a hash computed when the program starts.

Create `token/transfer_test.go` with a `TestTransferTopic` that fails with `t.Errorf` when `TransferTopic.Hex()` is not `0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef`. `cast sig-event "Transfer(address,address,uint256)"` prints the same value.

### 4.2 Decode a Transfer

This task turns one raw log into a struct, in four parts.

Add this to `transfer.go`, importing `"errors"`, `"fmt"`, `"math/big"`, `"github.com/ethereum/go-ethereum/common"` and `"github.com/ethereum/go-ethereum/core/types"`.

```go
// Transfer is one decoded ERC-20 Transfer event.
type Transfer struct {
	From        common.Address
	To          common.Address
	Value       *big.Int
	BlockNumber uint64
}

// DecodeTransfer turns a raw log into a Transfer.
func DecodeTransfer(transferLog types.Log) (Transfer, error)
```

The parameter is called `transferLog` because `log` is the name of a package in Go's standard library, and a variable with that name hides it.

1. When `len(transferLog.Topics) != 3`, return `Transfer{}, fmt.Errorf("expected 3 topics, got %d", len(transferLog.Topics))`.
2. When `transferLog.Topics[0] != TransferTopic`, return `Transfer{}, errors.New("not a Transfer event")`.
3. Read the value with `value, err := DecodeUint256(transferLog.Data)`, and when that fails, return `Transfer{}, fmt.Errorf("reading value: %w", err)`.
4. Return the struct, with `From: common.BytesToAddress(transferLog.Topics[1].Bytes())`, `To` the same way from `Topics[2]`, `Value: value`, `BlockNumber: transferLog.BlockNumber`, and `nil` as the error.

`Transfer{}` is a `Transfer` with every field at its zero value, which is what a function returns next to an error. `BytesToAddress` keeps the last 20 bytes of the topic, the reverse of the left padding in task 2.3.

Part 1 is what tells a token transfer from an NFT transfer. ERC-721 declares `Transfer(address indexed from, address indexed to, uint256 indexed tokenId)`, whose signature text is identical, so its topic 0 is the same hash. The only difference is that `tokenId` is indexed too, so an NFT transfer has four topics and no data.

### 4.3 Test the decoding

This task builds one sample log by hand, checks that it decodes, and then breaks it four ways.

Add these to `transfer_test.go`. The two addresses and the helper are shared by the tests in this file and in task 5.5.

```go
var (
	sender   = common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60")
	receiver = common.HexToAddress("0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97")
)

// sampleTransferLog builds the log a token emits when sender sends 5000000 units to receiver.
func sampleTransferLog() types.Log {
	return types.Log{
		Topics: []common.Hash{
			TransferTopic,
			common.BytesToHash(sender.Bytes()),
			common.BytesToHash(receiver.Bytes()),
		},
		Data:        common.FromHex("0x00000000000000000000000000000000000000000000000000000000004c4b40"),
		BlockNumber: 24000000,
	}
}
```

`BytesToHash` pads an address on the left to 32 bytes, which is how the node stores an indexed address. `0x4c4b40` is 5000000, which is 5 USDC. A function that builds a fresh log on every call lets each test change its own copy without touching the others.

Write `TestDecodeTransfer` with no table. Call `transfer, err := DecodeTransfer(sampleTransferLog())`, fail with `t.Fatalf` on an error, and then check each field with `t.Errorf`: `transfer.From == sender`, `transfer.To == receiver`, `transfer.Value.String() == "5000000"` and `transfer.BlockNumber == 24000000`. Two `common.Address` values can be compared with `==`, since they are arrays and not pointers.

Then write `TestDecodeTransferErrors`. Each row holds a function that breaks the sample log in one way.

```go
func TestDecodeTransferErrors(t *testing.T) {
	approvalTopic := common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")
	cases := []struct {
		name   string
		change func(transferLog *types.Log)
	}{
		{"other event", func(transferLog *types.Log) { transferLog.Topics[0] = approvalTopic }},
		// add the other rows from the table below
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			transferLog := sampleTransferLog()
			testCase.change(&transferLog)
			_, err := DecodeTransfer(transferLog)
			// your checks go here, the same as in task 2.6
		})
	}
}
```

| name | change body | Expected log |
|---|---|---|
| other event | `transferLog.Topics[0] = approvalTopic` | `not a Transfer event` |
| nft transfer | `transferLog.Topics = append(transferLog.Topics, common.Hash{})` and `transferLog.Data = nil` | `expected 3 topics, got 4` |
| no topics | `transferLog.Topics = nil` | `expected 3 topics, got 0` |
| short data | `transferLog.Data = transferLog.Data[:31]` | `reading value: expected 32 bytes, got 31` |

`approvalTopic` is topic 0 of `Approval(address,address,uint256)`, another ERC-20 event with three topics. The `change` field holds a function, like `handle` in ethwatch's `follow`. It takes a pointer to the log, so its changes reach the copy the row passes to `DecodeTransfer`. The other rows fit on one line, but the "nft transfer" row changes two things, so its function needs a body of two lines.

```go
{"nft transfer", func(transferLog *types.Log) {
	transferLog.Topics = append(transferLog.Topics, common.Hash{})
	transferLog.Data = nil
}},
```

In the "short data" row, `transferLog.Data[:31]` keeps the first 31 bytes of the 32, one byte too few for `DecodeUint256`.

Run `go test -v ./token`. Then swap `Topics[1]` and `Topics[2]` in part 4 of `DecodeTransfer` and run again. `TestDecodeTransfer` fails with `got from 0x4838...`, since sender and receiver traded places. Swap them back.

### 4.4 Describe a transfer

This task writes the line ethtoken prints for each transfer.

Add this to `transfer.go`.

```go
// FormatTransfer describes one transfer in a single line.
func FormatTransfer(transfer Transfer, decimals uint8, symbol string) string
```

Return `fmt.Sprintf("block %d | %s -> %s | %s %s", transfer.BlockNumber, transfer.From.Hex(), transfer.To.Hex(), FormatUnits(transfer.Value, decimals), symbol)`. `Hex()` writes an address with its checksum capitals, the same result as ethkit's `ToChecksum`.

Add `TestFormatTransfer` to `transfer_test.go`. Decode `sampleTransferLog()`, call `got := FormatTransfer(transfer, 6, "USDC")`, and fail with `t.Errorf("got  %s\nwant %s", got, want)` when it differs from this line.

```
block 24000000 | 0x28C6c06298d514Db089934071355E5743bf21d60 -> 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97 | 5 USDC
```

The two spaces after `got` and the `\n` print the two lines one above the other, so a single wrong character is easy to spot. Run `go test -v ./token`.

## Step 5: abigen

This step has abigen write the contract code for you in five tasks, and checks your hand-made functions against it.

abigen is a tool shipped with go-ethereum. It reads a contract's ABI, the JSON a Solidity compiler writes next to the bytecode (the same `abi` field Foundry puts in `out/`), and writes a Go file with a function to encode each call and decode each reply and event. It handles every ABI type, including the strings that `name()` and `symbol()` return, which is where encoding by hand gets tedious.

### 5.1 The ABI file

This task writes the part of the ERC-20 ABI that ethtoken reads.

Create `erc20/erc20.abi.json` with this content.

```json
[
  {
    "type": "function",
    "name": "name",
    "inputs": [],
    "outputs": [{ "name": "", "type": "string" }],
    "stateMutability": "view"
  },
  {
    "type": "function",
    "name": "symbol",
    "inputs": [],
    "outputs": [{ "name": "", "type": "string" }],
    "stateMutability": "view"
  },
  {
    "type": "function",
    "name": "decimals",
    "inputs": [],
    "outputs": [{ "name": "", "type": "uint8" }],
    "stateMutability": "view"
  },
  {
    "type": "function",
    "name": "totalSupply",
    "inputs": [],
    "outputs": [{ "name": "", "type": "uint256" }],
    "stateMutability": "view"
  },
  {
    "type": "function",
    "name": "balanceOf",
    "inputs": [{ "name": "holder", "type": "address" }],
    "outputs": [{ "name": "", "type": "uint256" }],
    "stateMutability": "view"
  },
  {
    "type": "event",
    "name": "Transfer",
    "inputs": [
      { "name": "from", "type": "address", "indexed": true },
      { "name": "to", "type": "address", "indexed": true },
      { "name": "value", "type": "uint256", "indexed": false }
    ],
    "anonymous": false
  }
]
```

Each entry describes one function or event, the same way you would declare it in a Solidity interface. The file leaves out `transfer`, `approve`, `allowance` and the `Approval` event. The tradeoff is that the generated code cannot call them, which costs nothing here, since ethtoken only reads.

### 5.2 Add abigen to the module

This task records abigen in `go.mod`, so the module always runs the version that matches its go-ethereum.

```bash
go get -tool github.com/ethereum/go-ethereum/cmd/abigen@v1.17.11
```

`-tool` adds a `tool` line at the end of `go.mod`, and from then on `go tool abigen` runs exactly that version. The code abigen writes calls into go-ethereum, so the tool and the library must come from the same release, and pinning both to `v1.17.11` keeps them together. The tradeoff is that `go.mod` grows by several dozen lines, because abigen's own dependencies are listed there too. Installing abigen once for the whole computer keeps `go.mod` short, but then nothing ties its version to the library.

### 5.3 Generate the code

This task writes the instruction that runs abigen, and runs it.

Create `erc20/generate.go` with these lines.

```go
// Package erc20 holds the Go code abigen writes from erc20.abi.json.
package erc20

//go:generate go tool abigen --v2 --abi erc20.abi.json --pkg erc20 --type ERC20 --out erc20.go
```

A `//go:generate` line is a comment that the Go tools read as a command. `go generate` runs it inside that file's folder, while `go build` and `go test` ignore it. Writing the command there means nobody has to remember the flags. `--v2` asks for abigen's newer style, `--abi` names the input, `--pkg` the package of the output, `--type` the Go name for the contract, and `--out` the file to write. Note that there is no space between `//` and `go:generate`. With a space it is an ordinary comment. The file must also end with an empty line after the `//go:generate` line, because `go generate` reads the command up to the end of its line, and without a final line break it stops with `unexpected EOF`.

```bash
go generate ./...
```

The first run takes several seconds, because Go builds abigen first. Then `erc20/erc20.go` appears, starting with `// Code generated via abigen V2 - DO NOT EDIT.` Never change it by hand, since the next `go generate` overwrites it. Commit it with the rest, so someone running `go install` gets working code without abigen. The tradeoff is that after any change to the ABI file you must run `go generate` again, or the two drift apart.

### 5.4 Read the generated code

This task is reading only, to see that the generated code does what you did in steps 2 and 4.

Open `erc20/erc20.go` and find these six pieces.

| Piece | What it is | Your version |
|---|---|---|
| `NewERC20` | reads the ABI and returns an `*ERC20` that knows every function and event | none |
| `PackBalanceOf` | builds the calldata for `balanceOf`, and its comment shows `0x70a08231` | `EncodeBalanceOf` |
| `UnpackBalanceOf` | reads the reply into a `*big.Int` | `DecodeUint256` |
| `UnpackName` | reads a string reply, the part you did not write by hand | none |
| `ERC20Transfer` | the struct for one event, with `From`, `To`, `Value` and `Raw` (the log itself) | `Transfer` |
| `UnpackTransferEvent` | checks topic 0 and decodes the log | `DecodeTransfer` |

The v2 style splits a call the same way you did. A `Pack` function builds the bytes, and an `Unpack` function reads the reply. Sending is a third piece, `bind.Call` in go-ethereum's `bind/v2` package, which plays the part of your `BalanceOf` and appears in task 6.3. Done when you have found all six.

### 5.5 Check your code against abigen

This task uses abigen as a second opinion on your hand-made encoding and decoding.

Create `token/abigen_test.go` with `package token`, importing `"bytes"`, `"testing"`, `"github.com/ethereum/go-ethereum/common"` and `"github.com/i3arba/ethtoken/erc20"`. Write `TestMatchesAbigen` with no test table (no `cases` struct and no `t.Run` per row), starting with `generated := erc20.NewERC20()`, in two parts. Part 1 still uses a plain `for` loop over a short list of addresses, since each address only needs the same one check.

1. Loop over `[]common.Address{{}, sender, receiver}`, the zero address and the two addresses from task 4.3.

    ```go
    for _, holder := range []common.Address{{}, sender, receiver} {
    	mine := EncodeBalanceOf(holder)
    	theirs := generated.PackBalanceOf(holder)
    	// your check goes here
    }
    ```

    For each `holder`, compare `EncodeBalanceOf(holder)` with `generated.PackBalanceOf(holder)` using `bytes.Equal`, which reports whether two byte slices hold the same bytes, and fail with `t.Errorf("holder %s: mine %x, abigen %x", holder.Hex(), mine, theirs)` when they differ.
2. Build `transferLog := sampleTransferLog()`, decode it with `mine, err := DecodeTransfer(transferLog)` and `theirs, err := generated.UnpackTransferEvent(&transferLog)`, failing with `t.Fatalf` after each when `err` is not `nil`. Then fail with `t.Errorf("mine %+v, abigen %+v", mine, theirs)` when `mine.From != theirs.From`, `mine.To != theirs.To` or `mine.Value.Cmp(theirs.Value) != 0`. `%+v` prints a struct with its field names.

The `{}` in the address list is a `common.Address` with nothing set, and Go fills in the type from the list. `UnpackTransferEvent` takes a pointer to the log, hence `&transferLog`. The second `:=` is allowed even though `err` already exists, because `theirs` is new on that line, and `:=` only needs one new name on its left.

Run `go test -v ./token`. Done when every test passes, including the earlier ones.

## Step 6: command line

This step wires `token`, `erc20` and go-ethereum into `main.go` in seven small tasks, and checks it by hand.

ethtoken has three subcommands, `info <token>`, `balance <token> <holder>` and `transfers <token>`. Each one reads from the node once and exits, so nothing here runs in the background as in ethwatch.

### 6.1 Route the subcommands

This task replaces the temporary lines from task 1.4 with the usual structure.

Delete everything inside `main`, and every import except `"fmt"` and `"os"`, which `usage` and `fail` need. Go refuses to build with an unused import, and the others come back in later tasks. Then copy `usage` and `fail` from ethwatch. Change the usage text to three lines, `ethtoken info <token>`, `ethtoken balance <token> <holder>` and `ethtoken transfers <token>`. In `main`, call `usage()` when `len(os.Args) < 2`, then `switch os.Args[1]` with cases `"info"`, `"balance"` and `"transfers"` and the same `default` as ethwatch. `info` and `transfers` need `len(os.Args)` to be 3, and `balance` needs 4. Call `usage()` when the count is wrong.

Run `go run . hello` and see the unknown-command message.

### 6.2 Read an address and connect

This task writes two helpers that every subcommand uses.

```go
func parseAddress(text string) common.Address {
	checked, err := address.ToChecksum(text)
	if err != nil {
		fail(err)
	}
	if text != strings.ToLower(text) && text != checked {
		fail(fmt.Errorf("bad checksum, did you mean %s?", checked))
	}
	return common.HexToAddress(checked)
}

func connect() *ethclient.Client {
	url := os.Getenv("ETH_RPC_URL")
	if url == "" {
		fail(errors.New("ETH_RPC_URL is not set"))
	}
	client, err := ethclient.Dial(url)
	if err != nil {
		fail(err)
	}
	return client
}
```

`parseAddress` is the address check from ethwatch's `balance`, moved into a function because `balance` now reads two addresses. `connect` is ethwatch's without the URL in its return, since nothing here chooses between polling and a subscription. `address` is ethkit's package, imported as `"github.com/i3arba/ethkit/address"`.

### 6.3 Read the token's details with abigen

This task asks the token for its name, symbol, decimals and total supply, through the generated code.

```go
type tokenInfo struct {
	name        string
	symbol      string
	decimals    uint8
	totalSupply *big.Int
}

func readToken(ctx context.Context, client *ethclient.Client, tokenAddress common.Address) (tokenInfo, error) {
	contract := erc20.NewERC20()
	instance := contract.Instance(client, tokenAddress)
	options := &bind.CallOpts{Context: ctx}

	var info tokenInfo
	var err error
	info.name, err = bind.Call(instance, options, contract.PackName(), contract.UnpackName)
	if err != nil {
		return tokenInfo{}, fmt.Errorf("reading name: %w", err)
	}
	// symbol, decimals and totalSupply go here
	return info, nil
}
```

Import `"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"`, which Go knows as `bind`, the last word before the version. `contract.Instance` ties the ABI to one address and one client, and `bind.CallOpts` carries the context. `bind.Call` takes the instance, the options, the calldata from a `Pack` function and the `Unpack` function that reads the reply. `contract.UnpackName` has no `()`, because it hands over the function itself for `bind.Call` to run, like `handle` in ethwatch.

`bind.Call` returns whatever its `Unpack` function returns, a `string` for `UnpackName` and a `uint8` for `UnpackDecimals`. It can do that because it is generic, written once for any type, with the type filled in from the `Unpack` function you pass. You never write that type yourself. The fields are set with `=` and declared above, since `:=` cannot set a field of a struct.

Add the other three calls the same way, with `PackSymbol` and `UnpackSymbol`, `PackDecimals` and `UnpackDecimals`, and `PackTotalSupply` and `UnpackTotalSupply`. Their error messages start with `reading symbol`, `reading decimals` and `reading total supply`.

### 6.4 The info subcommand

This task prints the four details, and adds a context that gives up after 30 seconds.

Add these two lines in `main`, right after the `len(os.Args) < 2` check and before the `switch`, so every subcommand shares them.

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
```

`WithTimeout` gives a context that cancels itself after 30 seconds, so a node that never answers cannot hang ethtoken. `cancel` releases the timer early when `main` ends first. The tradeoff is that a node slower than 30 seconds fails, which for three or four small calls means something is wrong anyway.

In `case "info":`, call `tokenAddress := parseAddress(os.Args[2])`, `client := connect()` and `info, err := readToken(ctx, client, tokenAddress)`, and pass an error to `fail`. Then print four lines.

```go
fmt.Println("name:", info.name)
fmt.Println("symbol:", info.symbol)
fmt.Println("decimals:", info.decimals)
fmt.Println("total supply:", token.FormatUnits(info.totalSupply, info.decimals), info.symbol)
```

Run `go build`, then `./ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48`. Expect `USD Coin`, `USDC`, `6`, and a total supply of tens of billions of USDC, which changes every block.

### 6.5 The balance subcommand

This task reads a holder's balance with your own `BalanceOf`.

In `case "balance":`, read `tokenAddress` from `os.Args[2]` and `holder` from `os.Args[3]` with `parseAddress`, connect, and call `readToken` as in task 6.4. Then call `balance, err := token.BalanceOf(ctx, client, tokenAddress, holder)`, pass an error to `fail`, and print `fmt.Println(token.FormatUnits(balance, info.decimals), info.symbol)`.

`client` fits `token.Caller`, because `*ethclient.Client` has the `CallContract` method from task 2.7. `readToken` runs first, because the balance means nothing without the decimals and the symbol.

Run `go build`, then `./ethtoken balance 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48 0x28c6c06298d514db089934071355e5743bf21d60`. That holder is a Binance wallet, so expect a line such as `52363.119552 USDC`.

### 6.6 The transfers subcommand

This task asks the node for every `Transfer` the token emitted in the latest block, and prints them.

In `case "transfers":`, read the address, connect and call `readToken` as before. Then do these things in order.

1. Get the latest header with `header, err := client.HeaderByNumber(ctx, nil)`, and pass an error to `fail`.
2. Build the query that says which logs you want, with `"github.com/ethereum/go-ethereum"` imported. The paragraphs after this list explain each field.

    ```go
    query := ethereum.FilterQuery{
    	FromBlock: header.Number,
    	ToBlock:   header.Number,
    	Addresses: []common.Address{tokenAddress},
    	Topics:    [][]common.Hash{{token.TransferTopic}},
    }
    ```

3. Ask for the logs with `transferLogs, err := client.FilterLogs(ctx, query)`, and pass an error to `fail`.
4. Loop over `transferLogs`. Decode each with `token.DecodeTransfer`, pass an error to `fail`, and print `token.FormatTransfer(transfer, info.decimals, info.symbol)`.
5. After the loop, print `fmt.Printf("%d transfers in block %s\n", len(transferLogs), header.Number)`.

`FilterLogs` sends `eth_getLogs`. `FromBlock` and `ToBlock` are the same, so the query covers one block. `Addresses` keeps only logs from this token, since every ERC-20 emits the same topic 0. `Topics` is a list of positions, and each position holds a list of accepted values, so `{{token.TransferTopic}}` means "topic 0 must be the Transfer hash, the other topics can be anything". A second inner list holding a sender's address would ask for transfers from that address only, which is how indexed parameters pay off.

The query covers one block because node providers limit how many blocks one `eth_getLogs` may span (Alchemy's free plan allows 10), and a busy token like USDC emits dozens of transfers per block. The tradeoff is that a quiet token often prints only `0 transfers in block ...`.

Run `go build`, then `./ethtoken transfers 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48`.

### 6.7 Try it by hand

This task checks every path through `main` once, including the failures.

Run `go build`, then each command below, with `echo $?` after it for the exit code. Amounts and block numbers change constantly, so those rows only need the right shape.

| Command | Prints | Exit code |
|---|---|---|
| `./ethtoken` | the usage text | 1 |
| `./ethtoken hello` | `unknown command: "hello"` and the usage text | 1 |
| `./ethtoken info` | the usage text | 1 |
| `ETH_RPC_URL= ./ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48` | `error: ETH_RPC_URL is not set` | 1 |
| `ETH_RPC_URL=http://127.0.0.1:1 ./ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48` | `error: reading name:` and `connection refused` | 1 |
| `./ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48` | `name: USD Coin`, `symbol: USDC`, `decimals: 6`, `total supply: ... USDC` | 0 |
| `./ethtoken info 0x6b175474e89094c44da98b954eedeac495271d0f` | `name: Dai Stablecoin`, `decimals: 18` and a supply with up to 18 decimals | 0 |
| `./ethtoken balance 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48 0x28c6c06298d514db089934071355e5743bf21d60` | a line like `52363.119552 USDC` | 0 |
| `./ethtoken transfers 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48` | lines like `block 26623497 \| 0xCa2B...27E3 -> 0x60d8...1A05 \| 80 USDC`, then `62 transfers in block 26623497` | 0 |
| `./ethtoken info 0x4838b106fce9647bdf1e7877bf73ce8b0bad5f97` | `error: reading name: no contract code at given address` | 1 |
| `./ethtoken info 0xbc4ca0eda7647a8ab7c2061c2e118a18a936f13d` | `error: reading decimals: execution reverted` | 1 |
| `./ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eB0ce3606eb48` | `error: bad checksum, did you mean 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48?` | 1 |
| `./ethtoken balance 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48 0x1234` | `error:` followed by your ethkit too-short message | 1 |

The `\|` in the table is only how a `|` is written inside a Markdown table, and the real output shows each address in full. The `0x4838...` row is the block builder from ethwatch, a wallet with no code, and `bind.Call` notices the empty reply and says so. That is the same check your `DecodeUint256` makes with its length test. The `0xbc4c...` row is the Bored Ape Yacht Club NFT contract, which has a `name` and a `symbol` but no `decimals`, so the call reverts. The checksum row is all lowercase except one capital `B` (in `eB0`), so it is neither plain lowercase nor the correct checksum.

Done when every row matches.

## Done for the whole project

The project is finished when all of these hold.

- `go test -race ./...` passes, also with Wi-Fi off.
- `go test -fuzz=FuzzFormatUnits -fuzztime=30s ./token` finds nothing.
- `go mod tidy` changes nothing, `go vet ./...` reports nothing and `gofmt -l .` prints no file names.
- `go generate ./...` followed by `git status` shows `erc20/erc20.go` unchanged, so the generated code matches the ABI file.
- Every row in task 6.7 matches.
- `git status` never lists `.env`, and `grep -rnE '(https?|wss?)://' --include='*.go' .` prints nothing, so no node URL lives in the code.

A commit per step keeps the history readable, as in ethwatch.
