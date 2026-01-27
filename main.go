package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/DeshErBojhaa/indexer/indexer"
	"github.com/DeshErBojhaa/indexer/store"
	"github.com/ethereum/go-ethereum/ethclient"
)

const (
	contractAddress = "0xA13Ddb14437A8F34897131367ad3ca78416d6bCa"
	topic           = "0x3e54d0825ed78523037d00a81759237eb436ce774bd546993ee67a1b67b6e766"
)

type endpoints struct {
	URL        string
	numWorkers int
	id         string
}

var RPCs = []endpoints{
	{"https://sepolia.drpc.org", 3, "drpc🟩"},
	{"https://ethereum-sepolia-rpc.publicnode.com", 3, "pubn🟦"},
	// {"https://rpc2.sepolia.org", 1, " rpc2🟥"}, // Unrliable data
	// {"https://rpc.sepolia.org", 1, " rpc🟥"},   // Unrliable data
}

func main() {
	ctx := context.Background()
	print := flag.Bool("print", false, "print records after ingest")
	flag.Parse()

	workers := make([]indexer.Worker, 0)
	for _, endpoint := range RPCs {
		for i := 0; i < endpoint.numWorkers; i++ {
			client, err := ethclient.DialContext(ctx, endpoint.URL)
			if err != nil {
				log.Fatalf("Failed to connect to Ethereum client: %v", err)
			}
			defer client.Close()
			workers = append(workers, indexer.Worker{Client: client, ID: fmt.Sprintf("%s-%d", endpoint.id, i)})
		}
	}

	indexer := indexer.New(ctx, workers[0].Client, contractAddress, topic)
	db := store.New()
	indexer.Run(ctx, workers, db)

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
