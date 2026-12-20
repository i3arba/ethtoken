# ethtoken

ethtoken is a small program you run in the terminal to look up tokens on Ethereum: what a token is called, how much of it someone holds, and who sent it to whom in the latest block.

## What it does

The program only reads from Ethereum and never changes anything. It cannot send tokens, needs no wallet, and never sees a private key.

A token, such as the USDC dollar coin, is a small program that lives on Ethereum and keeps a list of who owns how much. Anyone can ask it questions, such as its name or the balance of an address, and every time tokens move it leaves a public note saying who sent how much to whom. ethtoken asks those questions and reads those notes, then writes the answers in plain numbers, so a balance shows as `1.5 USDC` instead of the raw count of millionths the token stores.

## Why it exists

I'm a smart contract developer learning a programming language called Go, and this is the fourth of seven projects I'm building to learn it. The first, [ethkit](https://github.com/i3arba/ethkit), checks addresses and converts amounts. The second, [ethquery](https://github.com/i3arba/ethquery), asks a node simple questions, and the third, [ethwatch](https://github.com/i3arba/ethwatch), watches new blocks as they arrive. ethtoken is the first to talk to a token instead of to Ethereum itself, which is where my day job and Go meet. I wrote every line myself, and the step-by-step plan I followed is in [SPEC.md](SPEC.md).

## How to use it

You need Go installed, plus the web address of an Ethereum node, the same as for the earlier projects. Companies such as Alchemy and Infura give these out for free after sign-up, and some public ones need no account at all. Install ethtoken with one command.

```bash
go install github.com/i3arba/ethtoken@latest
```

Then tell your terminal which node to use. The address often contains a personal key, which is why ethtoken reads it from your terminal's settings instead of from a file someone could see.

```bash
export ETH_RPC_URL="your-node-address"
```

After that, you type `ethtoken`, what you want to know, and the token's address. Each example below shows the command and, underneath it, a sample of what it prints.

```bash
ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48
# name: USD Coin
# symbol: USDC
# decimals: 6
# total supply: 46627742821.061212 USDC

ethtoken balance 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48 0x28c6c06298d514db089934071355e5743bf21d60
# 52363.119552 USDC

ethtoken transfers 0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48
# block 26623497 | 0xCa2B28d9f91EfAE90C73b0Cc264bE1c6738927E3 -> 0x60d849b667a64382D2021152DD58A385d54d1A05 | 80 USDC
# ...
# 62 transfers in block 26623497
```

When something is wrong, ethtoken says what and stops. An address with no token behind it, such as a personal wallet, is reported as an error instead of showing a balance of zero, and a mistyped address is caught before anything is sent, the same way as in the earlier projects.

```bash
ethtoken info 0x4838b106fce9647bdf1e7877bf73ce8b0bad5f97
# error: reading name: no contract code at given address

ethtoken info 0xa0b86991c6218b36c1d19d4a2e9eB0ce3606eb48
# error: bad checksum, did you mean 0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48?
```

## How it works

ethtoken does the same job twice, once by hand and once with a helper, explained here without code.

Asking a token a question means sending it a short message in a fixed format, a short code that names the question followed by the details padded to a standard size. The answer comes back in the same format. For the balance question and for the transfer notes, I wrote that packing and unpacking myself, piece by piece. For the name, symbol and the rest, a tool called abigen reads the token's public description and writes that code automatically. Having both lets the tests compare my version with the generated one.

Tokens choose how many decimal places they use, six for USDC and eighteen for most others, so ethtoken reads that number from the token before showing any amount.

## How it's tested

Tests are small programs that run ethtoken's code with known inputs and check the answers automatically, and none of them use the internet.

The tests check the exact bytes of each message against values from Foundry, a tool smart contract developers already use. A pretend node lets them check what happens when a node fails or an address has no token. Transfer notes are built by hand, including broken ones and the similar-looking notes that NFTs leave, which ethtoken must refuse. One more kind of test, called fuzzing, throws millions of random amounts at the number formatting and checks that every answer matches what ethkit, my first project, says.

To run them yourself, from a copy of this project:

```bash
go test ./...
go test -fuzz=FuzzFormatUnits -fuzztime=30s ./token
```

## What's in this folder

The project is small, and each part has one job.

```
ethtoken/
├── main.go        reads what you type, connects to the node and prints
├── token/         the hand-written packing, amounts and transfer notes, and their tests
├── erc20/         the token's public description and the code abigen writes from it
├── .env.example   the node setting to fill in, with a placeholder
└── SPEC.md        the step-by-step plan I followed
```
