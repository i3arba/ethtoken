package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	// Create/connect a client using the secret on the .env file
	client, err := ethclient.Dial(os.Getenv("ETH_RPC_URL"))

	// Check if the connection was established as expected
	if err != nil {
		// If not, print which error was received
		fmt.Println(err)
		// And return, because we have nothing to do with an invalid client
		return
	}

	// Convert the address string into a EVM address
	usdc := common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48")

	// Prepare the calldata using the USDC address pointer and func sig to call
	call := ethereum.CallMsg{To: &usdc, Data: common.FromHex("0x313ce567")}
	// Execute the call using the above data and handle the return
	// `nil` means that we want the result for the latest block
	returned, err := client.CallContract(context.Background(), call, nil)
	// Print the answer
	fmt.Printf("%x %v\n", returned, err)
}
