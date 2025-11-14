package db

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/gocql/gocql"
)

type Transaction struct {
	AccountID string
	TxTime    time.Time
	Total     string
	Currency  string
}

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

func (db *DB) Close() {
	db.session.Close()
}
func (db *DB) GetTotalsForAccounts(accountIDs []string) (map[string]int64, error) {
	result := make(map[string]int64)
	if len(accountIDs) == 0 {
		return result, nil
	}

	args := make([]interface{}, len(accountIDs))
	for i, id := range accountIDs {
		u, err := gocql.ParseUUID(id)
		if err != nil {
			return nil, fmt.Errorf("invalid account ID %s: %w", id, err)
		}
		args[i] = u
	}

	// Build the IN query for SUM
	placeholders := makePlaceholders(len(args))
	query := fmt.Sprintf(
		"SELECT account_id, SUM(amount_cents) AS correct_total FROM transactions WHERE account_id IN (%s) GROUP BY account_id",
		strings.Join(placeholders, ","),
	)

	iter := db.session.Query(query, args...).Iter()

	var accountUUID gocql.UUID
	var sumCents int64
	for iter.Scan(&accountUUID, &sumCents) {
		result[accountUUID.String()] = sumCents
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	return result, nil
}

// helper to generate ["?", "?", ...] placeholders
func makePlaceholders(n int) []string {
	p := make([]string, n)
	for i := range n {
		p[i] = "?"
	}
	return p
}
