package main

import (
	"context"
	"log"

	"github.com/DeshErBojhaa/indexer/indexer"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddress = "0xA13Ddb14437A8F34897131367ad3ca78416d6bCa"
	topic           = "0x3e54d0825ed78523037d00a81759237eb436ce774bd546993ee67a1b67b6e766"
)

var RPCs = []string{
	"https://sepolia.drpc.org",
}

func main() {
	ctx := context.Background()
	client, err := ethclient.DialContext(ctx, RPCs[0])
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer client.Close()

	indexer, err := indexer.New(ctx, client, contractAddress, topic)
	if err != nil {
		log.Fatalf("Failed to create indexer: %v", err)
	}

	if err = indexer.Run(ctx, 1); err != nil {
		log.Fatalf("Failed to run indexer: %v", err)
	}
}
