package store

import (
	"fmt"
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

func RecordFromLog(log types.Log, block *types.Block) Record {
	return Record{
		BlockNumber: log.BlockNumber,
		BlockTime:   block.Time(),
		LogIndex:    log.Index,
		TxHash:      log.TxHash,
		ParentHash:  block.ParentHash(),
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
	fmt.Printf("SaveLog. Initial Block Number: %v\n", blockNumber)
	blockRecords := make(map[uint64][]Record)
	for records := range recordsCh {
		fmt.Printf("SaveLog. Received: %v Records\n", len(records))
		for _, record := range records {
			blockRecords[record.BlockNumber] = append(blockRecords[record.BlockNumber], record)
		}
		for k, val := range blockRecords {
			fmt.Printf("\tSaveLog. Block: %+v Has: %+v Logs\n", k, len(val))
		}
		for {
			records, ok := blockRecords[blockNumber]
			if !ok {
				break
			}
			fmt.Printf("Handled Block %v [Records: %v]           Cache Length: %v\n", blockNumber, len(records), len(blockRecords))
			delete(blockRecords, blockNumber)
			blockNumber++
		}
	}
}
