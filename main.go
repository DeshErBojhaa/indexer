package main

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddress = "0xA13Ddb14437A8F34897131367ad3ca78416d6bCa"
	topic           = "0x3e54d0825ed78523037d00a81759237eb436ce774bd546993ee67a1b67b6e766"
)

var RPCs = []string{
	"https://sepolia.drpc.org",
	"https://base-sepolia.drpc.org",
}

func main() {
	ctx := context.Background()
	client, err := ethclient.DialContext(ctx, RPCs[0])
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}

	address := common.HexToAddress(contractAddress)
	deployBlockHeight, err := DeployBlockHeight(ctx, client, address)
	if err != nil {
		log.Fatalf("Failed to get deploy block height: %v", err)
	}
	fmt.Printf("Deploy block height: %d\n", deployBlockHeight)
}

func DeployBlockHeight(ctx context.Context, client *ethclient.Client, address common.Address) (uint64, error) {
	latest, err := LatestBlock(ctx, client)
	if err != nil {
		return 0, err
	}

	code, err := client.CodeAt(ctx, address, nil)
	if err != nil {
		return 0, err
	}

	if len(code) == 0 {
		return 0, fmt.Errorf("no code at latest block %d", latest)
	}

	low, high := uint64(0), latest
	for low < high {
		mid := (low + high) / 2
		code, err := client.CodeAt(ctx, address, big.NewInt(int64(mid)))
		if err != nil {
			return 0, err
		}

		if len(code) == 0 {
			low = mid + 1
			continue
		}
		high = mid
	}
	return low, nil
}

func LatestBlock(ctx context.Context, client *ethclient.Client) (uint64, error) {
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, err
	}
	return header.Number.Uint64(), nil
}
