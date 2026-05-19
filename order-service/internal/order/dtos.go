package order

type CreateOrderRequest struct {
	AddressID uint `json:"address_id" validate:"required"`
}

type CreateDirectOrderRequest struct {
	ProductID uint `json:"product_id" validate:"required"`
	Quantity  int  `json:"quantity" validate:"required"`
	AddressID uint `json:"address_id" validate:"required"`
}

type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" validate:"required"`
}

type DeliverOrderRequest struct {
	OTP string `json:"otp" validate:"required"`
}

type TrackOrderResponse struct {
	OrderID   uint                    `json:"order_id"`
	Status    OrderStatus             `json:"status"`
	SubOrders []TrackSubOrderResponse `json:"sub_orders"`
}

type TrackSubOrderResponse struct {
	SubOrderID uint        `json:"sub_order_id"`
	SellerID   uint        `json:"seller_id"`
	Status     OrderStatus `json:"status"`
}
