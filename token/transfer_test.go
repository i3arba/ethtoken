package token

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const eventSig = "0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"

var (
	sender   = common.HexToAddress("0x28C6c06298d514Db089934071355E5743bf21d60")
	receiver = common.HexToAddress("0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97")
)

func TestTransferTopic(t *testing.T) {
	t.Run("test signature", func(t *testing.T) {
		sigReceived := TransferTopic.Hex()
		if sigReceived != eventSig {
			t.Errorf("func signature mismatch. Expected %s, got %s", sigReceived, eventSig)
		}
	})
}

func TestDecodeTransfer(t *testing.T) {
	t.Run("test decoding", func(t *testing.T) {
		transfer, err := DecodeTransfer(sampleTransferLog())
		if err != nil {
			t.Fatalf("unexpected erro: %s", err)
		}

		if transfer.From != sender {
			t.Errorf("expected %s, got %s", sender, transfer.From)
		}

		if transfer.To != receiver {
			t.Errorf("expected %s, got %s", receiver, transfer.To)
		}

		if transfer.Value.String() != "5000000" {
			t.Errorf("expected 5000000, got %s", transfer.Value.String())
		}

		if transfer.BlockNumber != 24000000 {
			t.Errorf("expected 24000000, got %v", transfer.BlockNumber)
		}
	})
}

func TestDecodeTransferErrors(t *testing.T) {
	approvalTopic := common.HexToHash("0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925")

	cases := []struct {
		name   string
		change func(transferLog *types.Log)
	}{
		{"other event", func(transferLog *types.Log) { transferLog.Topics[0] = approvalTopic }},
		{"nft transfer", func(transferLog *types.Log) {
			transferLog.Topics = append(transferLog.Topics, common.Hash{})
			transferLog.Data = nil
		}},
		{"no topics", func(transferLog *types.Log) { transferLog.Topics = nil }},
		{"short data", func(transferLog *types.Log) { transferLog.Data = transferLog.Data[:31] }},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			transferLog := sampleTransferLog()
			testCase.change(&transferLog)

			_, err := DecodeTransfer(transferLog)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			t.Log(err)
		})
	}
}

func TestFormatTransfer(t *testing.T) {
	t.Run("test formatting", func(t *testing.T) {
		transfer, err := DecodeTransfer(sampleTransferLog())
		if err != nil {
			t.Errorf("unexpected erro %s", err)
		}

		want := "block 24000000 | 0x28C6c06298d514Db089934071355E5743bf21d60 -> 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97 | 5 USDC"
		got := FormatTransfer(transfer, 6, "USDC")

		if got != want {
			t.Errorf("got %s\nwant %s", got, want)
		}
	})
}

//////////////////////////////
// 			Helper
//////////////////////////////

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
