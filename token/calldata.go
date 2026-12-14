package token

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Caller is anything that can run a read-only call against a contract.
type Caller interface {
	CallContract(ctx context.Context, call ethereum.CallMsg, blockNumber *big.Int) ([]byte, error)
}

// BalanceOf asks a token contract for the balance of holder, in the token's smallest unit.
// For tokenAddress and holder, I could've use `tokenAddress, holder common.Address`
func BalanceOf(ctx context.Context, caller Caller, tokenAddress common.Address, holder common.Address) (*big.Int, error) {
	if len(tokenAddress) != 20 {
		return nil, fmt.Errorf("invalid address received %x:", tokenAddress)
	}

	if len(holder) != 20 {
		return nil, fmt.Errorf("invalid address received %x:", holder)
	}

	call := ethereum.CallMsg{To: &tokenAddress, Data: EncodeBalanceOf(holder)}

	returned, err := caller.CallContract(ctx, call, nil)
	if err != nil {
		return nil, fmt.Errorf("calling balanceOf: %w", err)
	}

	return DecodeUint256(returned)
}

func DecodeUint256(returned []byte) (*big.Int, error) {
	if len(returned) != 32 {
		return nil, fmt.Errorf("expected 32 bytes, got %d", len(returned))
	}
	return new(big.Int).SetBytes(returned), nil
}

func EncodeBalanceOf(holder common.Address) []byte {
	// Left pad bytes is needed because an address has 20 bytes only
	// We need to pad left, topping up to 32 bytes, keeping the address in the right side
	return append(Selector("balanceOf(address)"), common.LeftPadBytes(holder.Bytes(), 32)...)
}

// Selector return the four bytes that name a function in calldata
// This is the GO version of `bytes4(keccak256("balanceOf(address)"))`
func Selector(signature string) []byte {
	// []byte(signature) turns the string into bytes
	// cryptoKeccak256(...) hashes the resulting bytes into 32 bytes
	// [:4] extract the first four and ignores the rest.
	return crypto.Keccak256([]byte(signature))[:4]
}
