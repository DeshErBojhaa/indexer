package store_test

import (
	"os"
	"testing"
	"time"

	"github.com/DeshErBojhaa/indexer/store"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

func TestPersistRecordsAndCount(t *testing.T) {
	db := testDB(t)

	records := []store.Record{
		{
			BlockNumber: 1,
			BlockTime:   10,
			LogIndex:    1,
			TxHash:      hashArray(common.HexToHash("0x01")),
			ParentHash:  hashArray(common.HexToHash("0x02")),
			InfoRoot:    hashArray(common.HexToHash("0x03")),
		},
		{
			BlockNumber: 2,
			BlockTime:   20,
			LogIndex:    2,
			TxHash:      hashArray(common.HexToHash("0x11")),
			ParentHash:  hashArray(common.HexToHash("0x12")),
			InfoRoot:    hashArray(common.HexToHash("0x13")),
		},
	}

	require.NoError(t, db.PersistRecords(records))

	count, err := db.Count()
	require.NoError(t, err)
	require.Equal(t, uint64(len(records)), count)

	for i, expected := range records {
		got, err := db.Get(uint64(i))
		require.NoError(t, err)
		require.Equal(t, expected, got)
	}
}

func TestSaveLogSkipsInvalidBlockTime(t *testing.T) {
	db := testDB(t)

	recordsCh := make(chan []store.Record, 1)
	errCh := make(chan error, 1)
	done := make(chan struct{})

	go func() {
		db.SaveLog(recordsCh, 5, errCh)
		close(done)
	}()

	records := []store.Record{
		{
			BlockNumber: 6,
			BlockTime:   0,
			LogIndex:    1,
			TxHash:      hashArray(common.HexToHash("0xaa")),
			ParentHash:  hashArray(common.HexToHash("0xbb")),
			InfoRoot:    hashArray(common.HexToHash("0xcc")),
		},
		{
			BlockNumber: 5,
			BlockTime:   100,
			LogIndex:    1,
			TxHash:      hashArray(common.HexToHash("0x10")),
			ParentHash:  hashArray(common.HexToHash("0x11")),
			InfoRoot:    hashArray(common.HexToHash("0x12")),
		},
		{
			BlockNumber: 5,
			BlockTime:   101,
			LogIndex:    2,
			TxHash:      hashArray(common.HexToHash("0x20")),
			ParentHash:  hashArray(common.HexToHash("0x21")),
			InfoRoot:    hashArray(common.HexToHash("0x22")),
		},
	}
	recordsCh <- records
	close(recordsCh)

	require.Eventually(t, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}, 2*time.Second, 10*time.Millisecond)

	select {
	case err := <-errCh:
		require.NoError(t, err)
	default:
	}

	count, err := db.Count()
	require.NoError(t, err)
	require.Equal(t, uint64(2), count)

	first, err := db.Get(0)
	require.NoError(t, err)
	second, err := db.Get(1)
	require.NoError(t, err)
	require.Equal(t, uint64(5), first.BlockNumber)
	require.Equal(t, uint64(5), second.BlockNumber)
	require.Equal(t, uint64(100), first.BlockTime)
	require.Equal(t, uint64(101), second.BlockTime)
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
