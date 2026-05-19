package order

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const OrderCreatedQueue = "order.created"
const OrderDeliveredQueue = "order.delivered"

type OrderEmailEvent struct {
	Name             string `json:"name"`
	Email            string `json:"email"`
	OrderID          string `json:"order_id"`
	TotalAmount      string `json:"total_amount"`
	Status           string `json:"status"`
	ShippingAddress  string `json:"shipping_address"`
	SellerSummary    string `json:"seller_summary"`
	InvoiceItemsHTML string `json:"invoice_items_html"`
	ItemsSummary     string `json:"items_summary"`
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
		Name:             name,
		Email:            email,
		OrderID:          fmt.Sprintf("%d", order.ID),
		TotalAmount:      fmt.Sprintf("%.2f", order.TotalAmount),
		Status:           string(order.Status),
		ShippingAddress:  orderShippingAddress(order),
		SellerSummary:    orderSellerSummary(order),
		InvoiceItemsHTML: orderInvoiceItemsHTML(order),
		ItemsSummary:     orderItemsSummary(order),
	}
}

func orderItemsSummary(order *Order) string {
	parts := []string{}

	for _, subOrder := range order.SubOrders {
		for _, item := range subOrder.Items {
			parts = append(
				parts,
				fmt.Sprintf("%s x%d = %.2f", item.ProductName, item.Quantity, item.Subtotal),
			)
		}
	}

	return strings.Join(parts, "\n")
}

func orderShippingAddress(order *Order) string {
	addressParts := []string{
		order.FullName,
		order.Phone,
		order.AddressLine1,
		order.AddressLine2,
		order.Landmark,
		order.City,
		order.State,
		order.Country,
		order.Pincode,
	}

	nonEmptyParts := []string{}
	for _, part := range addressParts {
		part = strings.TrimSpace(part)
		if part != "" {
			nonEmptyParts = append(nonEmptyParts, part)
		}
	}

	return strings.Join(nonEmptyParts, ", ")
}

func orderSellerSummary(order *Order) string {
	parts := make([]string, 0, len(order.SubOrders))

	for _, subOrder := range order.SubOrders {
		parts = append(
			parts,
			fmt.Sprintf(
				"Seller #%d - Suborder #%d - %s - INR %.2f",
				subOrder.SellerID,
				subOrder.ID,
				subOrder.Status,
				subOrder.Subtotal+subOrder.DeliveryFee,
			),
		)
	}

	return strings.Join(parts, "\n")
}

func orderInvoiceItemsHTML(order *Order) string {
	rows := []string{}

	for _, subOrder := range order.SubOrders {
		sellerLabel := fmt.Sprintf("Seller #%d", subOrder.SellerID)
		subOrderLabel := fmt.Sprintf("Suborder #%d", subOrder.ID)

		for _, item := range subOrder.Items {
			rows = append(rows, fmt.Sprintf(
				`<tr>
      <td style="padding:10px;border-bottom:1px solid #e5e7eb;">%s<br/><span style="color:#6b7280;font-size:12px;">%s</span></td>
      <td style="padding:10px;border-bottom:1px solid #e5e7eb;">%s</td>
      <td style="padding:10px;border-bottom:1px solid #e5e7eb;text-align:center;">%d</td>
      <td style="padding:10px;border-bottom:1px solid #e5e7eb;text-align:right;">INR %.2f</td>
      <td style="padding:10px;border-bottom:1px solid #e5e7eb;text-align:right;">INR %.2f</td>
    </tr>`,
				html.EscapeString(item.ProductName),
				html.EscapeString(subOrderLabel),
				html.EscapeString(sellerLabel),
				item.Quantity,
				item.Price,
				item.Subtotal,
			))
		}
	}

	return strings.Join(rows, "\n")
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
