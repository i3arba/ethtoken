package main

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/v2"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/i3arba/ethkit/address"
	"github.com/i3arba/ethtoken/erc20"
	"github.com/i3arba/ethtoken/token"
)

type tokenInfo struct {
	name        string
	symbol      string
	decimals    uint8
	totalSupply *big.Int
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	switch os.Args[1] {
	case "info":
		if len(os.Args) != 3 {
			usage()
		}

		tokenAddress := parseAddress(os.Args[2])
		client := connect()

		info, err := readToken(ctx, client, tokenAddress)
		if err != nil {
			fail(err)
		}

		fmt.Println("name:", info.name)
		fmt.Println("symbol:", info.symbol)
		fmt.Println("decimals:", info.decimals)
		fmt.Println("total supply:", token.FormatUnits(info.totalSupply, info.decimals), info.symbol)

	case "balance":
		if len(os.Args) != 4 {
			usage()
		}

		tokenAddress := parseAddress(os.Args[2])
		holder := parseAddress(os.Args[3])
		client := connect()

		info, err := readToken(ctx, client, tokenAddress)
		if err != nil {
			fail(err)
		}

		balance, err := token.BalanceOf(ctx, client, tokenAddress, holder)
		if err != nil {
			fail(err)
		}

		fmt.Println(token.FormatUnits(balance, info.decimals), info.symbol)

	case "transfers":
		if len(os.Args) != 3 {
			usage()
		}

		tokenAddress := parseAddress(os.Args[2])
		client := connect()

		info, err := readToken(ctx, client, tokenAddress)
		if err != nil {
			fail(err)
		}

		header, err := client.HeaderByNumber(ctx, nil)
		if err != nil {
			fail(err)
		}

		query := ethereum.FilterQuery{
			FromBlock: header.Number,
			ToBlock:   header.Number,
			Addresses: []common.Address{tokenAddress},
			Topics:    [][]common.Hash{{token.TransferTopic}},
		}

		transferLogs, err := client.FilterLogs(ctx, query)
		if err != nil {
			fail(err)
		}

		for _, logs := range transferLogs {
			transfer, err := token.DecodeTransfer(logs)
			if err != nil {
				fail(err)
			}
			fmt.Println(token.FormatTransfer(transfer, info.decimals, info.symbol))
		}

		fmt.Printf("%d transfers in block %s\n", len(transferLogs), header.Number)

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", os.Args[1])
		usage()
	}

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

	info.symbol, err = bind.Call(instance, options, contract.PackSymbol(), contract.UnpackSymbol)
	if err != nil {
		return tokenInfo{}, fmt.Errorf("reading symbol: %w", err)
	}

	info.decimals, err = bind.Call(instance, options, contract.PackDecimals(), contract.UnpackDecimals)
	if err != nil {
		return tokenInfo{}, fmt.Errorf("reading decimals: %w", err)
	}

	info.totalSupply, err = bind.Call(instance, options, contract.PackTotalSupply(), contract.UnpackTotalSupply)
	if err != nil {
		return tokenInfo{}, fmt.Errorf("reading totalSupply: %w", err)
	}

	return info, nil
}

// /////////////////////////////////////
//
//	Program Helpers
//
// /////////////////////////////////////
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

///////////////////////////////////////
//			Generic Helpers
///////////////////////////////////////

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, " ethtoken info <token>")
	fmt.Fprintln(os.Stderr, " ethtoken balance <token> <holder>")
	fmt.Fprintln(os.Stderr, " ethtoken transfers <token>")
	os.Exit(1)
}

func fail(err error) {
	// If the called function errors, print the error
	fmt.Fprintln(os.Stderr, "error:", err)
	// Exit to stop the program.
	os.Exit(1)
}
