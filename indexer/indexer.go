package indexer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

var RPCs = []string{
	"https://sepolia.drpc.org",
}

type Indexer struct {
	client     *ethclient.Client
	address    common.Address
	topic      common.Hash
	ferchRange blockRange
	chunk      uint16
}

type blockRange struct {
	start uint64
	end   uint64
}

func New(ctx context.Context, client *ethclient.Client, addressStr string, topic string) (*Indexer, error) {
	fmt.Printf("%+v\n", addressStr)
	address := common.HexToAddress(addressStr)
	ferchRange, err := FetchRange(ctx, client, address)
	if err != nil {
		return nil, fmt.Errorf("failed to get deploy block height: %v", err)
	}

	fmt.Printf("%+v\n", ferchRange)

	return &Indexer{
		client:     client,
		address:    address,
		topic:      common.HexToHash(topic),
		ferchRange: ferchRange,
		chunk:      10000,
	}, nil
}

func (idx *Indexer) Run(ctx context.Context, workerCount int) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	rngCh := make(chan blockRange)
	errCh := make(chan error, 1)
	logsCh := make(chan []types.Log, workerCount)
	defer close(errCh)
	defer close(logsCh)

	go func() {
		for err := range errCh {
			if errors.Is(err, ErrFatal) {
				cancel()
				return
			}
			log.Println("Non-fatal error:", err)
		}
	}()

	var wg sync.WaitGroup
	for range workerCount {
		wg.Go(func() {
			for rng := range rngCh {
				logs := idx.FetchLogs(ctx, rng.start, rng.end, errCh)
				logsCh <- logs
			}
		})
	}

	go func() {
		for logs := range logsCh {
			for _, log := range logs {
				fmt.Printf("Log: %+v %v\n", log.BlockNumber, log.Index)
			}
		}
	}()

	for from := idx.ferchRange.start; from < idx.ferchRange.end; from += uint64(idx.chunk) {
		to := min(from+uint64(idx.chunk), idx.ferchRange.end)
		rngCh <- blockRange{start: from, end: to}
	}
	close(rngCh)
	wg.Wait()
	return nil
}
