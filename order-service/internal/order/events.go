package order

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const OrderCreatedQueue = "order.created"
const OrderDeliveredQueue = "order.delivered"

type OrderEmailEvent struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	OrderID      string `json:"order_id"`
	TotalAmount  string `json:"total_amount"`
	Status       string `json:"status"`
	ItemsSummary string `json:"items_summary"`
}

func PublishOrderCreatedEmail(profile *UserProfileResponse, order *Order) error {
	return publishOrderEmailEvent(OrderCreatedQueue, orderEmailEvent(profile, order))
}

func PublishOrderDeliveredEmail(profile *UserProfileResponse, order *Order) error {
	return publishOrderEmailEvent(OrderDeliveredQueue, orderEmailEvent(profile, order))
}

func orderEmailEvent(profile *UserProfileResponse, order *Order) OrderEmailEvent {
	name := order.FullName
	email := ""
	if profile != nil {
		if profile.Name != "" {
			name = profile.Name
		}
		email = profile.Email
	}

	return OrderEmailEvent{
		Name:         name,
		Email:        email,
		OrderID:      fmt.Sprintf("%d", order.ID),
		TotalAmount:  fmt.Sprintf("%.2f", order.TotalAmount),
		Status:       string(order.Status),
		ItemsSummary: orderItemsSummary(order),
	}
}

func orderItemsSummary(order *Order) string {
	parts := make([]string, 0, len(order.Items))
	for _, item := range order.Items {
		parts = append(
			parts,
			fmt.Sprintf("%s x%d = %.2f", item.ProductName, item.Quantity, item.Subtotal),
		)
	}

	return strings.Join(parts, "\n")
}

func publishOrderEmailEvent(queueName string, payload OrderEmailEvent) error {
	if payload.Email == "" {
		return fmt.Errorf("email is required")
	}

	rabbitURL := os.Getenv("RABBITMQ_URL")
	if rabbitURL == "" {
		rabbitURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	queue, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return ch.PublishWithContext(
		ctx,
		"",
		queue.Name,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}
