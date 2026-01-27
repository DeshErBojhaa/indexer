package indexer

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

var ErrFatal = errors.New("fatal error")

// FetchLogs fetches the logs for the given topic from the given block range.
// It returns the logs sorted by block number and log index.
//
// TODO: Move client out of indexer so that we can use different client for different RPCs.
func (idx *Indexer) FetchLogs(ctx context.Context, client *ethclient.Client, from, to int64, errCh chan<- error) []types.Log {
	var (
		logs []types.Log
		err  error
	)

	maxAttempts := 3
	baseDelay := 500 // milliseconds

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		logs, err = client.FilterLogs(ctx, ethereum.FilterQuery{
			FromBlock: big.NewInt(from),
			ToBlock:   big.NewInt(to),
			Addresses: []common.Address{idx.address},
			Topics:    [][]common.Hash{{idx.topic}},
		})
		if err == nil {
			break
		}

		if ctx.Err() != nil {
			errCh <- ctx.Err()
			return nil
		}

		delay := baseDelay * (1 << (attempt - 1))
		select {
		case <-ctx.Done():
			errCh <- ctx.Err()
			return nil
		case <-time.After(time.Millisecond * time.Duration(delay)):
		}
	}

	if err != nil {
		errCh <- fmt.Errorf("%w: %v", ErrFatal, err)
	}

	sort.Slice(logs, func(i, j int) bool {
		if logs[i].BlockNumber == logs[j].BlockNumber {
			return logs[i].Index < logs[j].Index
		}
		return logs[i].BlockNumber < logs[j].BlockNumber
	})
	return logs
}

func FetchRange(ctx context.Context, client *ethclient.Client, address common.Address) (blockRange, error) {
	// latest, err := latestBlock(ctx, client)
	// if err != nil {
	// 	return blockRange{}, err
	// }

	// code, err := client.CodeAt(ctx, address, nil)
	// if err != nil {
	// 	return blockRange{}, err
	// }

	// if len(code) == 0 {
	// 	return blockRange{}, fmt.Errorf("no code at latest block %d", latest)
	// }

	// low, high := uint64(0), latest
	// for low < high {
	// 	mid := (low + high) / 2
	// 	code, err := client.CodeAt(ctx, address, big.NewInt(int64(mid)))
	// 	if err != nil {
	// 		return blockRange{}, err
	// 	}

	// 	if len(code) == 0 {
	// 		low = mid + 1
	// 		continue
	// 	}
	// 	high = mid
	// }
	// return blockRange{start: low, end: latest}, nil // TODO: Uncomment me
	return blockRange{start: 5157692, end: 5557692}, nil // TODO: Remove this
}

// func latestBlock(ctx context.Context, client *ethclient.Client) (uint64, error) {
// 	header, err := client.HeaderByNumber(ctx, nil)
// 	if err != nil {
// 		return 0, err
// 	}
// 	return header.Number.Uint64(), nil
// }
