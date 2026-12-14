package token

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// fakeCaller plays a node. It returns the reply and error it holds,
// and remembers the last call it got.
type fakeCaller struct {
	returned []byte
	err      error
	lastCall ethereum.CallMsg
}

func (fake *fakeCaller) CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error) {
	fake.lastCall = call
	return fake.returned, fake.err
}

func TestBalanceOf(t *testing.T) {
	// USDC
	tokenAddress := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")
	holder := common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60")

	fake := &fakeCaller{returned: common.FromHex("0x000000000000000000000000000000000000000000000000000000000000002a")}

	balance, err := BalanceOf(context.Background(), fake, tokenAddress, holder)
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if balance.String() != "42" {
		t.Errorf("expected 42 balance, received %s", balance.String())
	}

	if fake.lastCall.To == nil {
		t.Fatal("call had no target address")
	}

	if *fake.lastCall.To != tokenAddress {
		t.Errorf("call went to %s, want %s", fake.lastCall.To.Hex(), tokenAddress.Hex())
	}

	if common.Bytes2Hex(fake.lastCall.Data) != common.Bytes2Hex(EncodeBalanceOf(holder)) {
		t.Errorf("call sent the wrong bytes")
	}
}

func TestBalanceOfErrors(t *testing.T) {
	cases := []struct {
		name string
		fake *fakeCaller
	}{
		{"node error", &fakeCaller{err: errors.New("node down")}},
		{"not a contract", &fakeCaller{returned: []byte{}}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := BalanceOf(context.Background(), testCase.fake, common.Address{}, common.Address{})
			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			t.Log(err)
		})
	}
}

func TestDecodeUint256(t *testing.T) {
	cases := []struct {
		name     string
		returned string
		want     string
	}{
		{"six", "0x0000000000000000000000000000000000000000000000000000000000000006", "6"},
		{"one ether", "0x0000000000000000000000000000000000000000000000000de0b6b3a7640000", "1000000000000000000"},
		{"max uint256", "0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff", "115792089237316195423570985008687907853269984665640564039457584007913129639935"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			returned := common.FromHex(testCase.returned)
			got, err := DecodeUint256(returned)

			if err != nil {
				t.Fatalf("unexpected error received %v", err)
			}

			if got.String() != testCase.want {
				t.Errorf("got %s, want %s", got, testCase.want)
			}
		})
	}
}

func TestDecodeUint256Errors(t *testing.T) {
	cases := []struct {
		name     string
		returned string
	}{
		{"empty", "0x"},
		{"too short", "0x06"},
		{"too long", "0x00000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000006"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			returned := common.FromHex(testCase.returned)
			_, err := DecodeUint256(returned)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			t.Log(err)
		})
	}
}

func TestEncodeBalanceOf(t *testing.T) {
	cases := []struct {
		name   string
		holder string
		want   string
	}{
		{"zero address", "0x0000000000000000000000000000000000000000", "70a082310000000000000000000000000000000000000000000000000000000000000000"},
		{"binance", "0x28C6c06298d514Db089934071355E5743bf21d60", "70a0823100000000000000000000000028c6c06298d514db089934071355e5743bf21d60"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := EncodeBalanceOf(common.HexToAddress(testCase.holder))

			if len(got) != 36 {
				t.Fatalf("got %d bytes, want 36", len(got))
			}

			if common.Bytes2Hex(got) != testCase.want {
				t.Errorf("got %x, want %s", got, testCase.want)
			}
		})
	}
}

func TestSelector(t *testing.T) {
	cases := []struct {
		signature string
		want      string
	}{
		{"name()", "0x06fdde03"},
		{"symbol()", "0x95d89b41"},
		{"decimals()", "0x313ce567"},
		{"totalSupply()", "0x18160ddd"},
		{"balanceOf(address)", "0x70a08231"},
		// This should be the same as above, but it mutates
		// Because the type name is not expected
		// So, its threat as something else.
		{"balanceOf(address holder)", "0xe883a355"},
	}

	for _, testCase := range cases {
		t.Run(testCase.signature, func(t *testing.T) {
			// common.Bytes2Hex writes bytes as lowercase hex with no 0x,
			// which is why the test adds it.
			got := "0x" + common.Bytes2Hex(Selector(testCase.signature))

			if got != testCase.want {
				t.Errorf("got %s, want %s", got, testCase.want)
			}
		})
	}
}
