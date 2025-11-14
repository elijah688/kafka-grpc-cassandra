package main

import (
	"context"
	"encoding/json"
	"fmt"
	"kaf/internal/model"
	"log"

	"github.com/segmentio/kafka-go"
)

var brokers = []string{"localhost:29092", "localhost:39092", "localhost:49092"}

const (
	topic = "test-topic"
)

func main() {

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:  brokers,
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	})
	defer writer.Close()

	i := 0
	for {
		msg, err := json.Marshal(model.GenerateRandomTransaction())
		if err != nil {
			log.Fatal(fmt.Errorf("[Producer] Error writing message: %w", err))
			return
		}

		fmt.Printf("[Producer] Sending: %s\n", msg)

		if err := writer.WriteMessages(context.Background(),
			kafka.Message{
				Key:   fmt.Appendf(nil, "%d", i),
				Value: msg,
			},
		); err != nil {
			log.Fatal(fmt.Errorf("[Producer] Error writing message: %w", err))
			return
		}
		i++
	}
}
