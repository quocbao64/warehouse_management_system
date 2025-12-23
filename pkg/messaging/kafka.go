package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/wms/internal/config"
	"go.uber.org/zap"
)

type KafkaClient struct {
	writer  *kafka.Writer
	readers map[string]*kafka.Reader
	config  config.KafkaConfig
	logger  *zap.Logger
}

type Message struct {
	Key       string      `json:"key"`
	EventType string      `json:"event_type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

func NewKafkaClient(cfg config.KafkaConfig, logger *zap.Logger) (*KafkaClient, error) {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}

	logger.Info("Kafka writer initialized",
		zap.Strings("brokers", cfg.Brokers),
	)

	return &KafkaClient{
		writer:  writer,
		readers: make(map[string]*kafka.Reader),
		config:  cfg,
		logger:  logger,
	}, nil
}

func (k *KafkaClient) Close() error {
	// Close writer
	if err := k.writer.Close(); err != nil {
		k.logger.Error("Failed to close Kafka writer", zap.Error(err))
	}

	// Close all readers
	for topic, reader := range k.readers {
		if err := reader.Close(); err != nil {
			k.logger.Error("Failed to close Kafka reader",
				zap.String("topic", topic),
				zap.Error(err),
			)
		}
	}

	k.logger.Info("Kafka connections closed")
	return nil
}

func (k *KafkaClient) Publish(ctx context.Context, topic string, msg Message) error {
	msg.Timestamp = time.Now()

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	kafkaMsg := kafka.Message{
		Topic: topic,
		Key:   []byte(msg.Key),
		Value: data,
		Time:  msg.Timestamp,
	}

	if err := k.writer.WriteMessages(ctx, kafkaMsg); err != nil {
		return fmt.Errorf("failed to publish message to topic %s: %w", topic, err)
	}

	k.logger.Debug("Message published",
		zap.String("topic", topic),
		zap.String("key", msg.Key),
		zap.String("event_type", msg.EventType),
	)

	return nil
}

func (k *KafkaClient) PublishProductEvent(ctx context.Context, eventType string, productID string, data interface{}) error {
	msg := Message{
		Key:       productID,
		EventType: eventType,
		Data:      data,
	}

	return k.Publish(ctx, k.config.TopicProduct, msg)
}

func (k *KafkaClient) CreateReader(topic string) *kafka.Reader {
	if reader, exists := k.readers[topic]; exists {
		return reader
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        k.config.Brokers,
		Topic:          topic,
		GroupID:        k.config.GroupID,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		MaxWait:        1 * time.Second,
		StartOffset:    kafka.FirstOffset,
		CommitInterval: 1 * time.Second,
	})

	k.readers[topic] = reader
	k.logger.Info("Kafka reader created",
		zap.String("topic", topic),
		zap.String("groupID", k.config.GroupID),
	)

	return reader
}

func (k *KafkaClient) Consume(ctx context.Context, topic string, handler func(Message) error) error {
	reader := k.CreateReader(topic)

	k.logger.Info("Starting consumer", zap.String("topic", topic))

	for {
		select {
		case <-ctx.Done():
			k.logger.Info("Consumer stopped", zap.String("topic", topic))
			return nil
		default:
			kafkaMsg, err := reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				k.logger.Error("Failed to fetch message",
					zap.String("topic", topic),
					zap.Error(err),
				)
				continue
			}

			var msg Message
			if err := json.Unmarshal(kafkaMsg.Value, &msg); err != nil {
				k.logger.Error("Failed to unmarshal message",
					zap.String("topic", topic),
					zap.Error(err),
				)
				continue
			}

			if err := handler(msg); err != nil {
				k.logger.Error("Failed to handle message",
					zap.String("topic", topic),
					zap.String("key", msg.Key),
					zap.Error(err),
				)
				continue
			}

			if err := reader.CommitMessages(ctx, kafkaMsg); err != nil {
				k.logger.Error("Failed to commit message",
					zap.String("topic", topic),
					zap.Error(err),
				)
			}
		}
	}
}

// EnsureTopicExists creates a topic if it doesn't exist
func (k *KafkaClient) EnsureTopicExists(ctx context.Context, topic string, numPartitions int, replicationFactor int) error {
	conn, err := kafka.DialContext(ctx, "tcp", k.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka: %w", err)
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return fmt.Errorf("failed to get controller: %w", err)
	}

	controllerConn, err := kafka.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", controller.Host, controller.Port))
	if err != nil {
		return fmt.Errorf("failed to connect to controller: %w", err)
	}
	defer controllerConn.Close()

	topicConfigs := []kafka.TopicConfig{
		{
			Topic:             topic,
			NumPartitions:     numPartitions,
			ReplicationFactor: replicationFactor,
		},
	}

	err = controllerConn.CreateTopics(topicConfigs...)
	if err != nil {
		// Ignore error if topic already exists
		k.logger.Debug("Create topic result",
			zap.String("topic", topic),
			zap.Error(err),
		)
	}

	return nil
}
