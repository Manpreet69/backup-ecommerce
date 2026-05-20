package order

import (
	"order-service/pkg/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, h *Handler) {

	api := app.Group("/api/v1")

	orders := api.Group(
		"/orders",
		middleware.RequireAuth(),
		middleware.RequireRoles("buyer"),
	)

	orders.Post("/", h.CreateOrder)
	orders.Post("/direct", h.CreateDirectOrder)
	orders.Get("/", h.GetMyOrders)
	orders.Get("/:id", h.GetOrderDetails)
	orders.Get("/:id/track", h.TrackOrder)
	orders.Patch("/:id/cancel", h.CancelOrder)
	orders.Patch("/sub-orders/:id/cancel", h.CancelSubOrder)
	orders.Patch("/sub-orders/:id/deliver", h.DeliverOrder)
	orders.Patch("/:id/deliver", h.DeliverOrder)

	seller := api.Group(
		"/seller/orders",
		middleware.RequireAuth(),
		middleware.RequireRoles("seller"),
	)

	seller.Get("/", h.GetSellerOrders)
	seller.Patch("/:id/status", h.UpdateOrderStatus)
	seller.Patch("/:id/confirm", h.ConfirmOrder)
	seller.Patch("/:id/reject", h.RejectOrder)

	subOrders := api.Group(
		"/seller/sub-orders",
		middleware.RequireAuth(),
		middleware.RequireRoles("seller"),
	)

	subOrders.Get("/", h.GetSellerOrders)
	subOrders.Patch("/:id/status", h.UpdateOrderStatus)
	subOrders.Patch("/:id/confirm", h.ConfirmOrder)
	subOrders.Patch("/:id/reject", h.RejectOrder)
}
