// Package erc20 holds the Go code abigen writes from erc20.abi.json.
package erc20

//go:generate go tool abigen --v2 --abi erc20.abi.json --pkg erc20 --type ERC20 --out erc20.go
