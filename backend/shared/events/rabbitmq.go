package events

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/google/uuid"
	"backend/shared/models"
)

type EventPublisher struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
	source  string
}

func NewEventPublisher(source string) *EventPublisher {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp091.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	// Declare exchange
	err = channel.ExchangeDeclare(
		"hausr_events", // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	fmt.Println("Connected to RabbitMQ successfully")

	return &EventPublisher{
		conn:    conn,
		channel: channel,
		source:  source,
	}
}

func (ep *EventPublisher) PublishEvent(eventType models.EventType, data map[string]interface{}) error {
	event := models.Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
		Source:    ep.source,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	routingKey := string(eventType)

	err = ep.channel.Publish(
		"hausr_events", // exchange
		routingKey,     // routing key
		false,          // mandatory
		false,          // immediate
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
			MessageId:   event.ID,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	log.Printf("Published event: %s from %s", eventType, ep.source)
	return nil
}

func (ep *EventPublisher) Close() {
	if ep.channel != nil {
		ep.channel.Close()
	}
	if ep.conn != nil {
		ep.conn.Close()
	}
	fmt.Println("Disconnected from RabbitMQ")
}

type EventConsumer struct {
	conn     *amqp091.Connection
	channel  *amqp091.Channel
	queue    amqp091.Queue
	handlers map[models.EventType]func(models.Event) error
}

func NewEventConsumer(queueName string) *EventConsumer {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	conn, err := amqp091.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	// Declare exchange
	err = channel.ExchangeDeclare(
		"hausr_events", // name
		"topic",        // type
		true,           // durable
		false,          // auto-deleted
		false,          // internal
		false,          // no-wait
		nil,            // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	// Declare queue
	queue, err := channel.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		nil,       // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	return &EventConsumer{
		conn:     conn,
		channel:  channel,
		queue:    queue,
		handlers: make(map[models.EventType]func(models.Event) error),
	}
}

func (ec *EventConsumer) Subscribe(eventType models.EventType, handler func(models.Event) error) error {
	ec.handlers[eventType] = handler

	err := ec.channel.QueueBind(
		ec.queue.Name,   // queue name
		string(eventType), // routing key
		"hausr_events",    // exchange
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	return nil
}

func (ec *EventConsumer) StartConsuming() error {
	msgs, err := ec.channel.Consume(
		ec.queue.Name, // queue
		"",            // consumer
		true,          // auto-ack
		false,         // exclusive
		false,         // no-local
		false,         // no-wait
		nil,           // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	go func() {
		for msg := range msgs {
			var event models.Event
			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("Error unmarshaling event: %v", err)
				continue
			}

			if handler, exists := ec.handlers[event.Type]; exists {
				if err := handler(event); err != nil {
					log.Printf("Error handling event %s: %v", event.Type, err)
				}
			} else {
				log.Printf("No handler for event type: %s", event.Type)
			}
		}
	}()

	log.Printf("Started consuming events on queue: %s", ec.queue.Name)
	return nil
}

func (ec *EventConsumer) Close() {
	if ec.channel != nil {
		ec.channel.Close()
	}
	if ec.conn != nil {
		ec.conn.Close()
	}
}
