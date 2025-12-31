package kafka

import "github.com/confluentinc/confluent-kafka-go/v2/kafka"

func GetConfig() *kafka.ConfigMap {
	return &kafka.ConfigMap{
		"bootstrap.servers": "<YOUR_BOOTSTRAP_SERVER>",
		"security.protocol": "SASL_SSL",
		"sasl.mechanisms":   "PLAIN",
		"sasl.username":     "<YOUR_API_KEY>",
		"sasl.password":     "<YOUR_API_SECRET>",
		"group.id":          "go-demo-group",
		"auto.offset.reset": "earliest",
	}
}
