package token

import (
	"math/big"
	"testing"

	"github.com/i3arba/ethkit/units"
)

func TestFormatUnits(t *testing.T) {
	cases := []struct {
		amount   string
		decimals uint8
		want     string
	}{
		{"0", 6, "0"},
		{"1", 6, "0.000001"},
		{"1500000", 6, "1.5"},
		{"1000000", 6, "1"},
		{"123456789", 6, "123.456789"},
		{"1", 18, "0.000000000000000001"},
		{"42", 0, "42"},
		{"115792089237316195423570985008687907853269984665640564039457584007913129639935", 18, "115792089237316195423570985008687907853269984665640564039457.584007913129639935"},
	}

	for _, testCase := range cases {
		t.Run(testCase.want, func(t *testing.T) {
			amount, _ := new(big.Int).SetString(testCase.amount, 10)

			got := FormatUnits(amount, testCase.decimals)

			if got != testCase.want {
				t.Errorf("expected %s, got %s", testCase.want, got)
			}

			if amount.String() != testCase.amount {
				t.Errorf("input changed to %s", amount)
			}
		})
	}
}

func FuzzFormatUnits(f *testing.F) {
	f.Add(uint64(1500000000000000000), uint8(2))
	f.Fuzz(func(t *testing.T, amount uint64, unitIndex uint8) {
		unitNames := []string{"wei", "gwei", "ether"}
		unitDecimals := []uint8{0, 9, 18}
		index := int(unitIndex) % len(unitNames)

		got := FormatUnits(new(big.Int).SetUint64(amount), unitDecimals[index])

		want, err := units.Convert(new(big.Int).SetUint64(amount).String(), "wei", unitNames[index])
		if err != nil {
			t.Fatalf("ethkit failed: %v", err)
		}

		if got != want {
			t.Errorf("FormatUnits(%d, %d) = %s, ethkit says %s", amount, unitDecimals[index], got, want)
		}
	})
}
