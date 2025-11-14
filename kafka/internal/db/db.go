package db

import (
	"fmt"
	"kaf/internal/model"
	"log"
	"time"

	"github.com/gocql/gocql"
)

type DB struct {
	session *gocql.Session
}

func NewCassandraDB(hosts []string, keyspace string) *DB {
	cluster := gocql.NewCluster(hosts...)
	cluster.Keyspace = keyspace
	cluster.Consistency = gocql.Quorum
	cluster.Timeout = 5 * time.Second
	cluster.NumConns = 2

	session, err := cluster.CreateSession()
	if err != nil {
		log.Fatal("Unable to connect to Cassandra:", err)
	}

	fmt.Println("Connected to Cassandra!")
	return &DB{session: session}
}

func (db *DB) InsertTransactionsAndTotals(txs []model.Transaction) error {
	if len(txs) == 0 {
		return nil
	}

	batch := db.session.NewBatch(gocql.LoggedBatch)

	for _, tx := range txs {
		accountUUID, err := gocql.ParseUUID(tx.AccountID)
		if err != nil {
			return fmt.Errorf("invalid account ID %s: %w", tx.AccountID, err)
		}

		batch.Query(
			"INSERT INTO transactions (account_id, tx_time, tx_id, amount_cents, currency, type) VALUES (?, ?, ?, ?, ?, ?)",
			accountUUID,
			tx.TxTime,
			gocql.TimeUUID(),
			tx.Total,
			tx.Currency,
			tx.Type,
		)

	}

	if err := db.session.ExecuteBatch(batch); err != nil {
		return fmt.Errorf("failed to execute batch: %w", err)
	}

	return nil
}

func (db *DB) Close() {
	db.session.Close()
}
