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
		TrackOrderResponse{
			OrderID: order.ID,
			Status:  order.Status,
		},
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
		"seller orders fetched successfully",
		orders,
	)
}

func (h *Handler) ConfirmOrder(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
	}

	if err := h.Service.ConfirmOrder(sellerID, uint(orderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order confirmed successfully",
		nil,
	)
}

func (h *Handler) RejectOrder(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
	}

	if err := h.Service.RejectOrder(sellerID, uint(orderID)); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order rejected successfully",
		nil,
	)
}

func (h *Handler) UpdateOrderStatus(c *fiber.Ctx) error {
	sellerID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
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
		uint(orderID),
		req.Status,
	); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order status updated successfully",
		nil,
	)
}

func (h *Handler) DeliverOrder(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	orderID, err := strconv.Atoi(c.Params("id"))
	if err != nil || orderID <= 0 {
		return utils.ErrorResponse(c, 400, "invalid order id")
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
		uint(orderID),
		req.OTP,
	); err != nil {
		return utils.ErrorResponse(c, 400, err.Error())
	}

	return utils.SuccessResponse(
		c,
		200,
		"order delivered successfully",
		nil,
	)
}
