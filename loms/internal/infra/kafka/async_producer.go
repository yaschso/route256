package kafka

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

type AsyncProducer struct {
	asyncProducer sarama.AsyncProducer
	topic         string
}

func NewAsyncProducer(brokers []string, topic string) (*AsyncProducer, error) {
	const (
		maxRetries = 10
		retryDelay = 5 * time.Second
	)

	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true
	config.Producer.RequiredAcks = sarama.WaitForAll // Ждём подтверждения от всех реплик
	config.Producer.Retry.Max = 5                    // Количество попыток повторной отправки
	config.Producer.Timeout = 10 * time.Second
	config.Net.DialTimeout = 5 * time.Second
	config.Net.ReadTimeout = 5 * time.Second
	config.Net.WriteTimeout = 5 * time.Second

	var producer sarama.AsyncProducer
	var err error

	for i := 0; i < maxRetries; i++ {
		if err = checkBrokersAvailable(brokers, config); err != nil {
			println(fmt.Sprintf("Brokers check failed (attempt %d/%d): %v", i+1, maxRetries, err))
			time.Sleep(retryDelay)
			continue
		}
		println("broker available")

		producer, err = sarama.NewAsyncProducer(brokers, config)
		if err != nil {
			println(fmt.Sprintf("Producer creation failed (attempt %d/%d): %v", i+1, maxRetries, err))
			time.Sleep(retryDelay)
			continue
		}
		println("producer created")

		if err = safeCheckTopicAvailable(brokers, topic, config); err != nil {
			log.Printf("Topic check failed (attempt %d/%d): %v", i+1, maxRetries, err)
			producer.AsyncClose()
			//println(fmt.Sprintf("Topic check failed (attempt %d/%d): %v", i+1, maxRetries, err))
			time.Sleep(retryDelay)
			continue
		}
		println("topic available")

		return &AsyncProducer{
			asyncProducer: producer,
			topic:         topic,
		}, nil
	}

	return nil, fmt.Errorf("failed to initialize Kafka producer after %d attempts: %w", maxRetries, err)
}

func checkBrokersAvailable(brokers []string, config *sarama.Config) error {
	client, err := sarama.NewClient(brokers, config)
	if err != nil {
		return err
	}
	defer client.Close()

	_, err = client.Controller()
	return err
}

func safeCheckTopicAvailable(brokers []string, topic string, config *sarama.Config) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in checkTopicAvailable: %v", r)
		}
	}()
	return checkTopicAvailable(brokers, topic, config)
}

func checkTopicAvailable(brokers []string, topic string, config *sarama.Config) error {
	admin, err := sarama.NewClusterAdmin(brokers, config)
	if err != nil {
		return err
	}
	defer admin.Close()

	topics, err := admin.ListTopics()
	if err != nil {
		return err
	}

	if _, exists := topics[topic]; !exists {
		return fmt.Errorf("topic %s does not exist", topic)
	}

	return nil
}

func (p *AsyncProducer) SendMessage(key, value string) error {
	if p == nil || p.asyncProducer == nil {
		return errors.New("kafka producer is not initialized")
	}

	msg := &sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.StringEncoder(value),
	}

	p.asyncProducer.Input() <- msg

	select {
	case <-p.asyncProducer.Successes():
		return nil
	case err := <-p.asyncProducer.Errors():
		return fmt.Errorf("failed to produce message to topic %s: %w", p.topic, err)
	case <-time.After(10 * time.Second):
		return errors.New("kafka producer timeout")
	}
}

func (p *AsyncProducer) Close() error {
	if p == nil || p.asyncProducer == nil {
		return nil
	}
	return p.asyncProducer.Close()
}
