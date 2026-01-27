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
	chunk      int64
}

type blockRange struct {
	start int64
	end   int64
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
				logs := idx.FetchLogs(ctx, rng.start, rng.end, errCh)
				headerCache := make(map[int64]*types.Header)
				records := make([]store.Record, 0, idx.chunk)

				for _, log := range logs {
					var err error
					header, ok := headerCache[int64(log.BlockNumber)]
					if !ok {
						header, err = idx.client.HeaderByNumber(ctx, big.NewInt(int64(log.BlockNumber)))
						if err != nil {
							errCh <- fmt.Errorf("%w failed to get block: %v", ErrFatal, err)
						}
						headerCache[int64(log.BlockNumber)] = header
					}
					record := store.RecordFromLog(log, header)
					records = append(records, record)
				}

				for blk := rng.start; blk < rng.end; blk++ {
					_, ok := headerCache[blk]
					if ok {
						continue
					}
					records = append(records, store.Record{BlockNumber: uint64(blk)})
				}
				recordsCh <- records
			}
		})
	}

	go func() {
		store := store.New()
		defer store.Close()
		store.SaveLog(recordsCh, uint64(idx.ferchRange.start), errCh)
	}()

	for from := idx.ferchRange.start; from <= idx.ferchRange.end; from += idx.chunk {
		to := min(from+idx.chunk, idx.ferchRange.end)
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
