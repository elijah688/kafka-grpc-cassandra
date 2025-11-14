package main

import (
	"context"
	"encoding/json"
	"fmt"
	"kaf/internal/db"
	"kaf/internal/model"
	"log"

	kafka "github.com/segmentio/kafka-go"
)

var brokers = []string{"localhost:29092", "localhost:39092", "localhost:49092"}

const (
	topic   = "test-topic"
	groupID = "my-consumer-group"
)

const BATCH_SIZE = 5

func main() {
	ddb := db.NewCassandraDB([]string{"127.0.0.1"}, "transactions_keyspace")
	transChan := make(chan model.Transaction)
	errChan := make(chan error)

	for i := range 3 {

		go func(id int, tc chan model.Transaction) {
			reader := kafka.NewReader(kafka.ReaderConfig{
				Brokers:     brokers,
				Topic:       topic,
				GroupID:     groupID,
				MinBytes:    1,
				MaxBytes:    10e6,
				StartOffset: kafka.FirstOffset,
			})
			defer reader.Close()

			for {
				data, err := reader.ReadMessage(context.Background())
				if err != nil {
					errChan <- err
					return
				}

				var p model.Transaction
				if err := json.Unmarshal(data.Value, &p); err != nil {
					errChan <- err
					return
				}
				fmt.Println(p.AccountID)
				transChan <- p

			}
		}(i, transChan)

	}

	go func() {

		tmp := make([]model.Transaction, 0, BATCH_SIZE)
		for t := range transChan {
			tmp = append(tmp, t)

			fmt.Println(len(tmp))

			if len(tmp) == BATCH_SIZE {
				fmt.Println("BY. WINNING", len(tmp))
				if err := ddb.InsertTransactionsAndTotals(tmp); err != nil {
					errChan <- err
					return
				}
				tmp = make([]model.Transaction, 0, BATCH_SIZE)

			}

		}

	}()

	for err := range errChan {
		if err != nil {
			log.Fatal(err)
		}
	}

}
