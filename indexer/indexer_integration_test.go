package indexer

import (
	"context"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/DeshErBojhaa/indexer/store"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

const (
	testTimeout = 500 * time.Millisecond
	testTick    = 10 * time.Millisecond
)

func TestIndexerRun_PersistsLogs(t *testing.T) {
	api := &mockEthAPI{
		logs: []types.Log{
			{
				BlockNumber: 3,
				Index:       0,
				Topics:      []common.Hash{},
				TxHash:      common.HexToHash("0x30"),
				Data:        common.HexToHash("0x3001").Bytes(),
			},
			{
				BlockNumber: 1,
				Index:       2,
				Topics:      []common.Hash{},
				TxHash:      common.HexToHash("0x12"),
				Data:        common.HexToHash("0x1201").Bytes(),
			},
			{
				BlockNumber: 1,
				Index:       1,
				Topics:      []common.Hash{},
				TxHash:      common.HexToHash("0x11"),
				Data:        common.HexToHash("0x1101").Bytes(),
			},
		},
		headers: map[uint64]*types.Header{
			1: newHeader(1, 111, common.HexToHash("0xaa")),
			3: newHeader(3, 333, common.HexToHash("0xbb")),
		},
	}
	client := newTestClient(t, api)
	idx := &Indexer{
		address:    common.HexToAddress("0x1"),
		topic:      common.HexToHash("0x2"),
		ferchRange: blockRange{start: 1, end: 4},
		chunk:      10,
	}
	db := testDB(t)
	workers := []Worker{{ID: "w1", Client: client}}

	idx.Run(context.Background(), workers, db)

	require.Eventually(t, func() bool {
		count, err := db.Count()
		if err != nil {
			return false
		}
		return count == 3
	}, 2*testTimeout, 10*testTick)

	expected := []store.Record{
		store.RecordFromLog(api.logs[2], api.headers[1]),
		store.RecordFromLog(api.logs[1], api.headers[1]),
		store.RecordFromLog(api.logs[0], api.headers[3]),
	}
	for i, record := range expected {
		got, err := db.Get(uint64(i))
		require.NoError(t, err)
		require.Equal(t, record, got)
	}
}

func newHeader(number uint64, timestamp uint64, parentHash common.Hash) *types.Header {
	return &types.Header{
		ParentHash: parentHash,
		Difficulty: big.NewInt(1),
		Number:     new(big.Int).SetUint64(number),
		Time:       timestamp,
	}
}

func testDB(t *testing.T) *store.DB {
	t.Helper()

	tempDir := t.TempDir()
	oldWd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tempDir))

	db := store.New()
	t.Cleanup(func() {
		_ = db.Close()
		_ = os.Chdir(oldWd)
	})
	return db
}
