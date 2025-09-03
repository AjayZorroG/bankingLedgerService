package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"banking-api/config"
	"banking-api/models"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
	topic  string
}

type KafkaConsumer struct {
	reader *kafka.Reader
}

func NewKafkaProducer(cfg *config.Config) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.KafkaBrokers...),
		Topic:        cfg.KafkaTopic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		Logger:       kafka.LoggerFunc(log.Printf),
		ErrorLogger:  kafka.LoggerFunc(log.Printf),
	}

	return &KafkaProducer{
		writer: writer,
		topic:  cfg.KafkaTopic,
	}
}

func NewKafkaConsumer(cfg *config.Config) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.KafkaBrokers,
		Topic:          cfg.KafkaTopic,
		GroupID:        cfg.ConsumerGroup,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
		Logger:         kafka.LoggerFunc(log.Printf),
		ErrorLogger:    kafka.LoggerFunc(log.Printf),
	})

	return &KafkaConsumer{
		reader: reader,
	}
}

func (p *KafkaProducer) ProduceTransaction(ctx context.Context, transaction *models.TransactionMessage) error {
	message, err := json.Marshal(transaction)
	if err != nil {
		return fmt.Errorf("failed to marshal transaction: %v", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(transaction.AccountID),
		Value: message,
		Time:  time.Now(),
	})

	if err != nil {
		return fmt.Errorf("failed to produce message: %v", err)
	}

	return nil
}

func (c *KafkaConsumer) ConsumeTransactions(ctx context.Context, handler func(*models.TransactionMessage) error) error {
	const maxRetries = 3
	deadLetterTopic := "banking-dead-letter"
	producer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: c.reader.Config().Brokers,
		Topic:   deadLetterTopic,
	})
	defer producer.Close()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				log.Printf("Error reading message: %v", err)
				continue
			}

			var transaction models.TransactionMessage
			if err := json.Unmarshal(msg.Value, &transaction); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			var lastErr error
			for attempt := 1; attempt <= maxRetries; attempt++ {
				lastErr = handler(&transaction)
				if lastErr == nil {
					break
				}
				log.Printf("Retry %d/%d for transaction %s: %v", attempt, maxRetries, transaction.RequestID, lastErr)
				time.Sleep(time.Second * time.Duration(attempt))
			}
			if lastErr != nil {
				log.Printf("Sending transaction %s to dead letter queue", transaction.RequestID)
				dlqMsg, _ := json.Marshal(transaction)
				_ = producer.WriteMessages(ctx, kafka.Message{
					Key:   []byte(transaction.AccountID),
					Value: dlqMsg,
					Time:  time.Now(),
				})
			}
			// Offset is auto-committed by Kafka (see CommitInterval in reader config)
		}
	}
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
