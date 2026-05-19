package order

type OrderStatus string

const (
	OrderPending            OrderStatus = "PENDING"
	OrderPartiallyConfirmed OrderStatus = "PARTIALLY_CONFIRMED"
	OrderConfirmed          OrderStatus = "CONFIRMED"
	OrderRejected           OrderStatus = "REJECTED"
	OrderPacked             OrderStatus = "PACKED"
	OrderAgentAssigned      OrderStatus = "AGENT_ASSIGNED"
	OrderPartiallyShipped   OrderStatus = "PARTIALLY_SHIPPED"
	OrderShipped            OrderStatus = "SHIPPED"
	OrderOutForDelivery     OrderStatus = "OUT_FOR_DELIVERY"
	OrderDelivered          OrderStatus = "DELIVERED"
	OrderPartiallyCancelled OrderStatus = "PARTIALLY_CANCELLED"
	OrderCancelled          OrderStatus = "CANCELLED"
)
