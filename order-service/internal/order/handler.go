package order

import (
	"order-service/pkg/utils"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		Service: service,
	}
}

func (h *Handler) CreateOrder(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(uint)

	token := c.Get("Authorization")

	var req CreateOrderRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, 400, "invalid body")
	}

	order, err := h.Service.CreateOrder(
		userID,
		token,
		req,
	)

	if err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order created successfully",
		order,
	)
}

func (h *Handler) CreateDirectOrder(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(uint)
	token := c.Get("Authorization")

	var req CreateDirectOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, 400, "invalid body")
	}

	order, err := h.Service.CreateDirectOrder(
		userID,
		token,
		req,
	)

	if err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order created successfully",
		order,
	)
}

func (h *Handler) GetMyOrders(c *fiber.Ctx) error {

	userID := c.Locals("user_id").(uint)

	orders, err := h.Service.GetUserOrders(userID)
	if err != nil {
		return utils.ErrorResponse(c, 500, "failed to fetch orders")
	}

	return utils.SuccessResponse(
		c,
		200,
		"orders fetched successfully",
		orders,
	)
}

func (h *Handler) GetOrderDetails(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
	}

	order, err := h.Service.GetUserOrderByID(userID, uint(orderID))
	if err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order fetched successfully",
		order,
	)
}

func (h *Handler) TrackOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
	}

	order, err := h.Service.GetUserOrderByID(userID, uint(orderID))
	if err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order tracking fetched successfully",
		trackOrderResponse(order),
	)
}

func (h *Handler) CancelOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
	}

	if err := h.Service.CancelOrder(userID, uint(orderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order cancelled successfully",
		nil,
	)
}

func (h *Handler) GetSellerOrders(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	orders, err := h.Service.GetSellerOrders(sellerID)
	if err != nil {
		return utils.ErrorResponse(c, 500, "failed to fetch seller orders")
	}

	return utils.SuccessResponse(
		c,
		200,
		"seller suborders fetched successfully",
		orders,
	)
}

func (h *Handler) CancelSubOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	subOrderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || subOrderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid suborder id")
	}

	if err := h.Service.CancelSubOrder(userID, uint(subOrderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"suborder cancelled successfully",
		nil,
	)
}

func (h *Handler) ConfirmOrder(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	subOrderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || subOrderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid suborder id")
	}

	if err := h.Service.ConfirmOrder(sellerID, uint(subOrderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"suborder confirmed successfully",
		nil,
	)
}

func (h *Handler) RejectOrder(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	subOrderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || subOrderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid suborder id")
	}

	if err := h.Service.RejectOrder(sellerID, uint(subOrderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"suborder rejected successfully",
		nil,
	)
}

func (h *Handler) UpdateOrderStatus(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	subOrderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || subOrderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid suborder id")
	}

	var req UpdateOrderStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, 400, "invalid body")
	}

	if req.Status == "" {
		return utils.ErrorResponse(c, 400, "status is required")
	}

	req.Status = OrderStatus(strings.ToUpper(strings.TrimSpace(string(req.Status))))

	if err := h.Service.UpdateOrderStatus(
		sellerID,
		uint(subOrderID),
		req.Status,
	); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"suborder status updated successfully",
		nil,
	)
}

func (h *Handler) DeliverOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	subOrderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || subOrderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid suborder id")
	}

	var req DeliverOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ErrorResponse(c, 400, "invalid body")
	}

	if req.OTP == "" {
		return utils.ErrorResponse(c, 400, "otp is required")
	}

	if err := h.Service.DeliverOrder(
		userID,
		uint(subOrderID),
		req.OTP,
	); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"suborder delivered successfully",
		nil,
	)
}

func trackOrderResponse(order *Order) TrackOrderResponse {
	response := TrackOrderResponse{
		OrderID:   order.ID,
		Status:    order.Status,
		SubOrders: make([]TrackSubOrderResponse, 0, len(order.SubOrders)),
	}

	for _, subOrder := range order.SubOrders {
		response.SubOrders = append(response.SubOrders, TrackSubOrderResponse{
			SubOrderID: subOrder.ID,
			SellerID:   subOrder.SellerID,
			Status:     subOrder.Status,
		})
	}

	return response
}
