package store

import (
	"log"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.etcd.io/bbolt"
)

type store struct {
	db *bbolt.DB
}

type Record struct {
	BlockNumber uint64
	BlockTime   uint64
	LogIndex    uint
	TxHash      [common.HashLength]byte
	ParentHash  [common.HashLength]byte
	InfoRoot    [common.HashLength]byte
}

func RecordFromLog(log types.Log, header *types.Header) Record {
	return Record{
		BlockNumber: log.BlockNumber,
		BlockTime:   header.Time,
		LogIndex:    log.Index,
		TxHash:      log.TxHash,
		ParentHash:  header.ParentHash,
		InfoRoot:    common.Hash(log.Data),
	}
}

func New() *store {
	db, err := bbolt.Open("store.db", 0600, nil)
	if err != nil {
		log.Fatalf("Failed to open store: %v", err)
	}
	return &store{db: db}
}

func (s *store) Close() error {
	return s.db.Close()
}

func (s *store) SaveLog(recordsCh <-chan []Record, blockNumber uint64, errCh chan<- error) {
	blockRecords := make(map[uint64][]Record)
	for records := range recordsCh {
		for _, record := range records {
			blockRecords[record.BlockNumber] = append(blockRecords[record.BlockNumber], record)
		}

		for {
			_, ok := blockRecords[blockNumber]
			if !ok {
				break
			}
			delete(blockRecords, blockNumber)
			blockNumber++
		}
	}
}
