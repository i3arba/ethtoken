package token

import (
	"bytes"
	"github.com/ethereum/go-ethereum/common"
	"github.com/i3arba/ethtoken/erc20"
	"testing"
)

func TestMatchesAbigen(t *testing.T) {
	generated := erc20.NewERC20()

	for _, holder := range []common.Address{{}, sender, receiver} {
		mine := EncodeBalanceOf(holder)
		theirs := generated.PackBalanceOf(holder)

		if !bytes.Equal(mine, theirs) {
			t.Errorf("holder %s: mine %x, abigen %x", holder.Hex(), mine, theirs)
		}

	}
	transferLog := sampleTransferLog()

	mine, err := DecodeTransfer(transferLog)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	theirs, err := generated.UnpackTransferEvent(&transferLog)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if mine.From != theirs.From {
		t.Errorf("mine %+v, abigen %+v", mine, theirs)
	}

	if mine.To != theirs.To || mine.Value.Cmp(theirs.Value) != 0 {
		t.Errorf("mine %+v, abigen %+v", mine, theirs)
	}
}
