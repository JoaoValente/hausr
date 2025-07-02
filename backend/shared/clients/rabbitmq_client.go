package clients

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQClient struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

// EventPublisher alias for backward compatibility
type EventPublisher = RabbitMQClient

// Event represents a domain event
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
}

func NewRabbitMQClient(url string) (*RabbitMQClient, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	log.Println("Connected to RabbitMQ!")

	return &RabbitMQClient{
		conn:    conn,
		channel: ch,
	}, nil
}

// NewEventPublisher creates a new event publisher with exchange setup
func NewEventPublisher(source string) *RabbitMQClient {
	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@localhost:5672/"
	}

	client, err := NewRabbitMQClient(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	// Declare exchange
	err = client.channel.ExchangeDeclare(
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
	return client
}

func (r *RabbitMQClient) DeclareQueue(name string) (amqp.Queue, error) {
	return r.channel.QueueDeclare(
		name,  // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
}

func (r *RabbitMQClient) PublishMessage(queueName string, message []byte) error {
	_, err := r.DeclareQueue(queueName)
	if err != nil {
		return err
	}

	return r.channel.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        message,
		})
}

// PublishEvent publishes a domain event
func (r *RabbitMQClient) PublishEvent(eventType string, data map[string]interface{}, source string) error {
	event := Event{
		ID:        uuid.New().String(),
		Type:      eventType,
		Data:      data,
		Timestamp: time.Now(),
		Source:    source,
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	routingKey := eventType

	err = r.channel.Publish(
		"hausr_events", // exchange
		routingKey,     // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
			MessageId:   event.ID,
		},
	)

	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	log.Printf("Published event: %s from %s", eventType, source)
	return nil
}

func (r *RabbitMQClient) ConsumeMessages(queueName string) (<-chan amqp.Delivery, error) {
	_, err := r.DeclareQueue(queueName)
	if err != nil {
		return nil, err
	}

	return r.channel.Consume(
		queueName, // queue
		"",        // consumer
		true,      // auto-ack
		false,     // exclusive
		false,     // no-local
		false,     // no-wait
		nil,       // args
	)
}

func (r *RabbitMQClient) Close() error {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}

// Common event types constants
const (
	PropertyCreated    = "property.created"
	PropertyUpdated    = "property.updated"
	PropertyDeleted    = "property.deleted"
	UserRegistered     = "user.registered"
	UserLoggedIn       = "user.logged_in"
	AuctionCreated     = "auction.created"
	AuctionStarted     = "auction.started"
	AuctionEnded       = "auction.ended"
	BidPlaced          = "bid.placed"
	TransactionCreated = "transaction.created"
	TransactionUpdated = "transaction.updated"
)
