package token

import (
	"math/big"
	"strings"
)

// FormatUnits writes an amount in a token's smallest unit as a decimal number.
func FormatUnits(amount *big.Int, decimals uint8) string {
	// This is doing 10^decimals. E.g.: 10ˆ18
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	// QuoRem stands for Quotient and Remainder
	// So, its first argument is set to the Quotient and the last to the remainder
	whole, remainder := new(big.Int).QuoRem(amount, scale, new(big.Int))

	// When remainder is 0
	if remainder.Sign() == 0 {
		// Return only the whole, because there is no fraction
		return whole.String()
	}

	// Conver the big int into a String
	fraction := remainder.String()
	// Pad it with zeros on the left
	fraction = strings.Repeat("0", int(decimals)-len(fraction)) + fraction

	// Return whole + fraction padded on the right. So it drops trailing zeros.
	return whole.String() + "." + strings.TrimRight(fraction, "0")
}
