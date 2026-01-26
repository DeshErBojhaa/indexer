package indexer

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"sync"

	"github.com/DeshErBojhaa/indexer/store"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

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
	address := common.HexToAddress(addressStr)
	ferchRange, err := FetchRange(ctx, client, address)
	if err != nil {
		return nil, fmt.Errorf("failed to get deploy block height: %v", err)
	}

	return &Indexer{
		client:     client,
		address:    address,
		topic:      common.HexToHash(topic),
		ferchRange: ferchRange,
		chunk:      10000,
	}, nil
}

func (idx *Indexer) Run(ctx context.Context, workerCount int) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)
	recordsCh := make(chan []store.Record, workerCount)
	defer close(errCh)
	defer close(recordsCh)

	rngCh := make(chan blockRange)

	var wg sync.WaitGroup
	for range workerCount {
		wg.Go(func() {
			for rng := range rngCh {
				blockCache := make(map[uint64]*types.Block)
				logs := idx.FetchLogs(ctx, rng.start, rng.end, errCh)
				records := make([]store.Record, 0, len(logs))

				for _, log := range logs {
					var err error
					block, ok := blockCache[log.BlockNumber]
					if !ok {
						block, err = idx.client.BlockByNumber(ctx, big.NewInt(int64(log.BlockNumber)))
						if err != nil {
							errCh <- fmt.Errorf("%w failed to get block: %v", ErrFatal, err)
						}
						blockCache[log.BlockNumber] = block
					}
					record := store.RecordFromLog(log, block)
					records = append(records, record)
				}
				fmt.Printf("Unique Blocks in [%v-%v] => %+v\n", rng.start, rng.end, len(blockCache))
				recordsCh <- records
			}
		})
	}

	go func() {
		store := store.New()
		defer store.Close()
		store.SaveLog(recordsCh, idx.ferchRange.start, errCh)
	}()

	for from := idx.ferchRange.start; from < idx.ferchRange.end; from += uint64(idx.chunk) {
		to := min(from+uint64(idx.chunk), idx.ferchRange.end)
		rngCh <- blockRange{start: from, end: to}
	}
	close(rngCh)

	go func() {
		for err := range errCh {
			if errors.Is(err, ErrFatal) {
				cancel()
				return
			}
			log.Println("Non-fatal error:", err)
		}
	}()

	wg.Wait()
}
