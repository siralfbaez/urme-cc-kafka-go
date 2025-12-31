package main

import (
	"fmt"
	"log"
	"urme-cc-kafka-go/internal/kafka"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func main() {
	c, err := ckafka.NewConsumer(kafka.GetConfig())
	if err != nil {
		log.Fatalf("Failed to create consumer: %s", err)
	}
	defer c.Close()

	c.SubscribeTopics([]string{"demo-topic"}, nil)

	fmt.Println("Waiting for messages...")
	for {
		ev := c.Poll(100)
		if ev == nil {
			continue
		}

		switch e := ev.(type) {
		case *ckafka.Message:
			fmt.Printf("Received: %s\n", string(e.Value))
		case ckafka.Error:
			fmt.Printf("Error: %v\n", e)
		}
	}
}
