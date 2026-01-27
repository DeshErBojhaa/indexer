package store

import (
	"encoding/binary"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

const recordSize = 116 // 8 + 8 + 4 + 32 + 32 + 32

type Record struct {
	BlockNumber uint64
	BlockTime   uint64
	LogIndex    uint32
	TxHash      [common.HashLength]byte
	ParentHash  [common.HashLength]byte
	InfoRoot    [common.HashLength]byte
}

func RecordFromLog(log types.Log, header *types.Header) Record {
	return Record{
		BlockNumber: log.BlockNumber,
		BlockTime:   header.Time,
		LogIndex:    uint32(log.Index),
		TxHash:      log.TxHash,
		ParentHash:  header.ParentHash,
		InfoRoot:    common.Hash(log.Data),
	}
}

func (r *Record) Serialize() []byte {
	bytes := make([]byte, recordSize)
	offset := 0
	binary.BigEndian.PutUint64(bytes[offset:], r.BlockNumber)
	offset += 8
	binary.BigEndian.PutUint64(bytes[offset:], r.BlockTime)
	offset += 8
	binary.BigEndian.PutUint32(bytes[offset:], r.LogIndex)
	offset += 4
	copy(bytes[offset:], r.TxHash[:])
	offset += common.HashLength
	copy(bytes[offset:], r.ParentHash[:])
	offset += common.HashLength
	copy(bytes[offset:], r.InfoRoot[:])
	offset += common.HashLength
	return bytes
}

func DeserializeRecord(data []byte) (Record, error) {
	if len(data) != recordSize {
		return Record{}, fmt.Errorf("unexpected record size: %d != %d", len(data), recordSize)
	}

	var record Record
	offset := 0

	record.BlockNumber = binary.BigEndian.Uint64(data[offset:])
	offset += 8
	record.BlockTime = binary.BigEndian.Uint64(data[offset:])
	offset += 8
	record.LogIndex = binary.BigEndian.Uint32(data[offset:])
	offset += 4
	copy(record.TxHash[:], data[offset:offset+common.HashLength])
	offset += common.HashLength
	copy(record.ParentHash[:], data[offset:offset+common.HashLength])
	offset += common.HashLength
	copy(record.InfoRoot[:], data[offset:offset+common.HashLength])
	offset += common.HashLength

	return record, nil
}

func encodeUint64(value uint64) []byte {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, value)
	return data
}
