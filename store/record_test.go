package store_test

import (
	"bytes"
	"testing"

	"github.com/DeshErBojhaa/indexer/store"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

func TestRecordSerializeDeserialize(t *testing.T) {
	t.Parallel()

	txHash := hashArray(common.HexToHash("0x01"))
	parentHash := hashArray(common.HexToHash("0x02"))
	infoRoot := hashArray(common.HexToHash("0x03"))

	record := store.Record{
		BlockNumber: 12,
		BlockTime:   123456,
		LogIndex:    7,
		TxHash:      txHash,
		ParentHash:  parentHash,
		InfoRoot:    infoRoot,
	}

	serialized := record.Serialize()
	deserialized, err := store.DeserializeRecord(serialized)
	require.NoError(t, err)
	require.Equal(t, record, deserialized)
}

func TestDeserializeRecordSizeError(t *testing.T) {
	t.Parallel()

	_, err := store.DeserializeRecord(bytes.Repeat([]byte{0x01}, store.RecordSize-1))
	require.Error(t, err)
}

func TestRecordFromLog(t *testing.T) {
	t.Parallel()

	log := types.Log{
		BlockNumber: 99,
		Index:       4,
		TxHash:      common.HexToHash("0x1234"),
		Data:        common.HexToHash("0x9999").Bytes(),
	}
	header := &types.Header{
		Time:       111,
		ParentHash: common.HexToHash("0xabcd"),
	}

	record := store.RecordFromLog(log, header)
	require.Equal(t, log.BlockNumber, record.BlockNumber)
	require.Equal(t, header.Time, record.BlockTime)
	require.Equal(t, uint32(log.Index), record.LogIndex)
	require.Equal(t, hashArray(log.TxHash), record.TxHash)
	require.Equal(t, hashArray(header.ParentHash), record.ParentHash)
	require.Equal(t, hashArray(common.Hash(log.Data)), record.InfoRoot)
}

func hashArray(hash common.Hash) [common.HashLength]byte {
	var out [common.HashLength]byte
	copy(out[:], hash[:])
	return out
}
