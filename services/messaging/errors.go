package messaging

import "errors"

var (
	ErrKafkaNotInitialized    = errors.New("Kafka client not initialized")
	ErrRabbitMQNotInitialized = errors.New("RabbitMQ client not initialized")
)
