package token

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// This is a var and not a constant because GO only allow const for values
// known without running code, and this requires a hash computed when the program starts
// TransferTopic is the hash that marks a log as a Transfer event.
var TransferTopic = crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)"))

// Transfer is one decoded ERC-20 Transfer event.
type Transfer struct {
	From        common.Address
	To          common.Address
	Value       *big.Int
	BlockNumber uint64
}

// DecodeTransfer turns a raw log into a Transfer.
func DecodeTransfer(transferLog types.Log) (Transfer, error) {
	if len(transferLog.Topics) != 3 {
		return Transfer{}, fmt.Errorf("expected 3 topics, got %d", len(transferLog.Topics))
	}

	if transferLog.Topics[0] != TransferTopic {
		return Transfer{}, errors.New("not a Transfer event")
	}

	value, err := DecodeUint256(transferLog.Data)

	if err != nil {
		return Transfer{}, fmt.Errorf("reading value: %w", err)
	}

	return Transfer{
		From:        common.BytesToAddress(transferLog.Topics[1].Bytes()),
		To:          common.BytesToAddress(transferLog.Topics[2].Bytes()),
		Value:       value,
		BlockNumber: transferLog.BlockNumber,
	}, nil
}

func FormatTransfer(transfer Transfer, decimals uint8, symbol string) string {
	return fmt.Sprintf(
		"block %d | %s -> %s | %s %s",
		transfer.BlockNumber,
		transfer.From.Hex(),
		transfer.To.Hex(),
		FormatUnits(transfer.Value, decimals), symbol,
	)
}
