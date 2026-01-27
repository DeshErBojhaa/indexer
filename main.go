package main

import (
	"context"
	"flag"
	"log"

	"github.com/DeshErBojhaa/indexer/indexer"
	"github.com/DeshErBojhaa/indexer/store"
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
	print := flag.Bool("print", false, "print records after ingest")
	flag.Parse()
	client, err := ethclient.DialContext(ctx, RPCs[0])
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer client.Close()

	indexer := indexer.New(ctx, client, contractAddress, topic)
	db := store.New()
	indexer.Run(ctx, 3, db)

	if *print {
		total, err := db.Count()
		if err != nil {
			log.Fatalf("Failed to count records: %v", err)
		}
		log.Printf("Total records: %d", total)
		for i := uint64(0); i < min(total, 10); i++ {
			record, err := db.Get(i)
			if err != nil {
				log.Fatalf("Failed to get record: %v", err)
			}
			log.Printf("Record [%d]: Block=%d Time=%d LogIndex=%d", i, record.BlockNumber, record.BlockTime, record.LogIndex)
		}
	}
	if err := db.Close(); err != nil {
		log.Fatalf("Failed to close database: %v", err)
	}
}
