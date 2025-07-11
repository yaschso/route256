package kafka

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

type OrderConsumer struct {
	consumerGroup sarama.ConsumerGroup
	topics        []string
}

func NewOrderConsumer(brokers []string, groupID string, topics []string) (*OrderConsumer, error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V2_8_0_0

	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Offsets.AutoCommit.Enable = false
	cfg.Consumer.Offsets.Retry.Max = 3
	cfg.Consumer.Group.Rebalance.Timeout = 30 * time.Second
	cfg.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{
		sarama.NewBalanceStrategyRange(),
	}

	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 3

	consumer, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, fmt.Errorf("create consumer group: %w", err)
	}

	return &OrderConsumer{
		consumerGroup: consumer,
		topics:        topics,
	}, nil
}

func (c *OrderConsumer) Run(ctx context.Context) error {
	handler := &orderHandler{}

	errorChan := make(chan error)
	defer close(errorChan)

	go func() {
		for err := range c.consumerGroup.Errors() {
			select {
			case errorChan <- err:
			case <-ctx.Done():
				return
			}
		}
	}()

	log.Printf("Subscribed to topics: %v", c.topics)
	for {
		select {
		case err := <-errorChan:
			log.Printf("Critical Kafka consumer error: %v", err)
			return fmt.Errorf("kafka consumer error: %w", err)

		case <-ctx.Done():
			log.Println("Shutting down consumer by context")
			return nil

		default:
			if err := c.consumerGroup.Consume(ctx, c.topics, handler); err != nil {
				return fmt.Errorf("consume error: %w", err)
			}
		}
	}
}

func (c *OrderConsumer) Close() error {
	return c.consumerGroup.Close()
}

type orderHandler struct{}

func (h *orderHandler) Setup(session sarama.ConsumerGroupSession) error {
	claims := session.Claims()
	for topic, partitions := range claims {
		log.Printf("Consumer %s assigned partitions: topic=%s partitions=%v",
			session.MemberID(), topic, partitions)
	}
	return nil
}

func (h *orderHandler) Cleanup(sarama.ConsumerGroupSession) error {
	log.Println("Consumer released partitions")
	return nil
}

func (h *orderHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		log.Printf(
			"New message: topic=%s partition=%d offset=%d key=%s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Key),
		)

		if err := h.handleMessage(msg.Value); err != nil {
			log.Printf("Message processing failed: %v", err)
			continue
		}

		session.MarkMessage(msg, "")
		session.Commit()
	}
	return nil
}

func (h *orderHandler) handleMessage(data []byte) error {
	log.Printf("Processing message: %s", string(data))
	return nil
}
