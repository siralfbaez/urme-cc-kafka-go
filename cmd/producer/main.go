package main

import (
	"fmt"
	"log"

	// THIS MUST MATCH YOUR go.mod NAME + THE INTERNAL PATH
	"urme-cc-kafka-go/internal/kafka"

	ckafka "github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func main() {
	// kafka.GetConfig() refers to your internal/kafka code
	config := kafka.GetConfig()

	// ckafka refers to the official Confluent library
	p, err := ckafka.NewProducer(config)
	if err != nil {
		log.Fatalf("Failed to create producer: %s", err)
	}
	defer p.Close()

	topic := "demo-topic"
	message := "New Year Test Message"

	err = p.Produce(&ckafka.Message{
		TopicPartition: ckafka.TopicPartition{Topic: &topic, Partition: ckafka.PartitionAny},
		Value:          []byte(message),
	}, nil)

	if err != nil {
		fmt.Printf("Produce failed: %v\n", err)
	}

	p.Flush(5000)
	fmt.Println("Message sent to Confluent Cloud!")
}
