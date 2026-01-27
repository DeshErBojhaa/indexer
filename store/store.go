package store

import (
	"encoding/binary"
	"fmt"
	"log"

	"go.etcd.io/bbolt"
)

const (
	recordsBucket = "records"
	indexBucket   = "index"
	nextIndexKey  = "nextIndex"
)

type DB struct {
	db *bbolt.DB
}

func New() *DB {
	db, err := bbolt.Open("indexer.db", 0600, nil)
	if err != nil {
		log.Fatalf("Failed to open store: %v", err)
	}

	if err := db.Update(func(tx *bbolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists([]byte(recordsBucket)); err != nil {
			return err
		}

		indexBucket, err := tx.CreateBucketIfNotExists([]byte(indexBucket))
		if err != nil {
			return err
		}

		if indexBucket.Get([]byte(nextIndexKey)) == nil {
			return indexBucket.Put([]byte(nextIndexKey), encodeUint64(0))
		}
		return nil
	}); err != nil {
		_ = db.Close()
		log.Fatalf("Failed to initialize store: %v", err)
	}

	return &DB{db: db}
}

func (db *DB) Close() error {
	return db.db.Close()
}

// SaveLog consumes a channel of record slices and persists records to the database in block order.
//
// How ordering is maintained:
// - The function buffers incoming slices of records (from multiple workers) in a map, grouping them by block number.
// - For each block, the function waits until it has seen all records with a specific BlockNumber.
// - Starting from the provided lowest blockNumber, it persists valid records block by block, in strictly ascending order (blockNumber++). 
//   It will not persist block N+1 until all records for block N have been processed.
// - Records with incomplete header enrichment (BlockTime == 0) are filtered out before being persisted, ensuring only complete records are stored.
// - After persisting, it removes the block from the buffer and proceeds to the next block, guaranteeing deterministic order in the database.
//
// This approach ensures that blocks are written to the database with logs in canonical order, even if workers supply blocks out-of-order.
func (db *DB) SaveLog(recordsCh <-chan []Record, blockNumber uint64, errCh chan<- error) {
	blockRecords := make(map[uint64][]Record)
	for records := range recordsCh {
		blocksByRecords := make(map[uint64][]uint64)
		for _, record := range records {
			blockRecords[record.BlockNumber] = append(blockRecords[record.BlockNumber], record)
		}

		for {
			records, ok := blockRecords[blockNumber]
			if !ok {
				break
			}
			validRecords := make([]Record, 0, len(records))
			for _, record := range records {
				if record.BlockTime == 0 {
					continue
				}
				validRecords = append(validRecords, record)
			}
			if err := db.PersistRecords(validRecords); err != nil {
				errCh <- err
				return
			}
			blocksByRecords[uint64(len(validRecords))] = append(blocksByRecords[uint64(len(validRecords))], blockNumber)
			delete(blockRecords, blockNumber)
			blockNumber++
		}
		for records, blocks := range blocksByRecords {
			if records == 0 {
				continue
			}
			log.Printf("\tDB: Persisted %d records for %d blocks: %v...\n", records, len(blocks), blocks[:min(4, len(blocks))])
		}
	}
}

func (db *DB) PersistRecords(validRecords []Record) error {
	if len(validRecords) == 0 {
		return nil
	}

	return db.db.Update(func(tx *bbolt.Tx) error {
		recordsBucket := tx.Bucket([]byte(recordsBucket))
		indexBucket := tx.Bucket([]byte(indexBucket))

		currentBytes := indexBucket.Get([]byte(nextIndexKey))
		index := binary.BigEndian.Uint64(currentBytes)
		for _, record := range validRecords {
			key := encodeUint64(index)
			if err := recordsBucket.Put(key, record.Serialize()); err != nil {
				return err
			}
			index++
		}
		return indexBucket.Put([]byte(nextIndexKey), encodeUint64(index))
	})
}

func (db *DB) Get(index uint64) (Record, error) {
	var record Record
	err := db.db.View(func(tx *bbolt.Tx) error {
		recordsBucket := tx.Bucket([]byte(recordsBucket))
		data := recordsBucket.Get(encodeUint64(index))
		if data == nil {
			return fmt.Errorf("record not found")
		}
		decoded, err := DeserializeRecord(data)
		if err != nil {
			return err
		}
		record = decoded
		return nil
	})
	return record, err
}

func (db *DB) Count() (uint64, error) {
	var total uint64
	err := db.db.View(func(tx *bbolt.Tx) error {
		indexBucket := tx.Bucket([]byte(indexBucket))
		index := indexBucket.Get([]byte(nextIndexKey))
		total = binary.BigEndian.Uint64(index)
		return nil
	})
	return total, err
}
