package order

import "errors"

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		Repo: repo,
	}
}

func (s *Service) CreateOrder(
	userID uint,
	token string,
	req CreateOrderRequest,
) (*Order, error) {

	cartItems, err := FetchCartItems(token)
	if err != nil {
		return nil, errors.New("failed to fetch cart")
	}

	order, err := s.createOrderFromItems(userID, token, req.AddressID, cartItems)
	if err != nil {
		return nil, err
	}

	if err := ClearCart(token); err != nil {
		return nil, errors.New("order created but failed to clear cart")
	}

	return order, nil
}

func (s *Service) CreateDirectOrder(
	userID uint,
	token string,
	req CreateDirectOrderRequest,
) (*Order, error) {
	if req.ProductID == 0 {
		return nil, errors.New("product id is required")
	}

	if req.Quantity <= 0 {
		return nil, errors.New("quantity must be at least 1")
	}

	product, err := FetchProduct(token, req.ProductID)
	if err != nil {
		return nil, errors.New("product not found")
	}

	if product.Stock < req.Quantity {
		return nil, errors.New(product.Title + " is out of stock")
	}

	item := cartItemFromProduct(*product, req.Quantity)

	return s.createOrderFromItems(
		userID,
		token,
		req.AddressID,
		[]CartItemResponse{item},
	)
}

func (s *Service) createOrderFromItems(
	userID uint,
	token string,
	addressID uint,
	items []CartItemResponse,
) (*Order, error) {
	if len(items) == 0 {
		return nil, errors.New("cart is empty")
	}

	selectedAddress, err := fetchSelectedAddress(token, addressID)
	if err != nil {
		return nil, err
	}

	if err := validateOrderItems(items); err != nil {
		return nil, err
	}

	tx := s.Repo.DB.Begin()
	txRepo := s.Repo.WithTx(tx)

	order := buildOrder(userID, selectedAddress, items)

	if err := txRepo.CreateOrder(order); err != nil {
		tx.Rollback()
		return nil, errors.New("failed to create order")
	}

	reducedItems := []CartItemResponse{}

	for _, item := range items {
		if err := ReduceInventory(item.ProductID, item.Quantity); err != nil {
			restoreCartInventory(reducedItems)
			tx.Rollback()
			return nil, errors.New("failed to update inventory")
		}

		reducedItems = append(reducedItems, item)
	}

	if err := tx.Commit().Error; err != nil {
		restoreCartInventory(reducedItems)
		return nil, errors.New("failed to commit order")
	}

	return order, nil
}

func fetchSelectedAddress(token string, addressID uint) (*AddressResponse, error) {
	addresses, err := FetchUserAddresses(token)
	if err != nil {
		return nil, errors.New("failed to fetch addresses")
	}

	for _, addr := range addresses {
		if addr.ID == addressID {
			return &addr, nil
		}
	}

	return nil, errors.New("address not found")
}

func validateOrderItems(items []CartItemResponse) error {
	for _, item := range items {
		if item.ProductID == 0 {
			return errors.New("product id is required")
		}

		if item.SellerID == 0 {
			return errors.New("seller not found for cart item")
		}

		if item.Quantity <= 0 {
			return errors.New("quantity must be at least 1")
		}

		inventory, err := FetchInventory(item.ProductID)
		if err != nil {
			return errors.New("failed to validate inventory")
		}

		if inventory.Stock < item.Quantity {
			return errors.New(item.ProductName + " is out of stock")
		}
	}

	return nil
}

func buildOrder(
	userID uint,
	selectedAddress *AddressResponse,
	items []CartItemResponse,
) *Order {
	order := &Order{
		UserID:       userID,
		AddressID:    selectedAddress.ID,
		FullName:     selectedAddress.FullName,
		Phone:        selectedAddress.Phone,
		AddressLine1: selectedAddress.AddressLine1,
		AddressLine2: selectedAddress.AddressLine2,
		Landmark:     selectedAddress.Landmark,
		City:         selectedAddress.City,
		State:        selectedAddress.State,
		Country:      selectedAddress.Country,
		Pincode:      selectedAddress.Pincode,
		Status:       OrderPending,
	}

	var total float64

	for _, item := range items {

		subtotal := float64(item.Quantity) * item.Price

		order.Items = append(order.Items, OrderItem{
			ProductID: item.ProductID,
			SellerID:  item.SellerID,

			ProductName:  item.ProductName,
			ProductImage: item.ProductImage,

			Quantity: item.Quantity,
			Price:    item.Price,
			Subtotal: subtotal,
		})

		total += subtotal
	}

	order.TotalAmount = total

	return order
}

func (s *Service) GetUserOrders(userID uint) ([]Order, error) {
	return s.Repo.FindOrdersByUser(userID)
}

func (s *Service) GetOrderByID(id uint) (*Order, error) {
	return s.Repo.FindOrderByID(id)
}

func (s *Service) GetUserOrderByID(userID uint, orderID uint) (*Order, error) {
	order, err := s.Repo.FindOrderByID(orderID)
	if err != nil {
		return nil, errors.New("order not found")
	}

	if order.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	return order, nil
}

func (s *Service) GetSellerOrders(sellerID uint) ([]Order, error) {
	return s.Repo.FindOrdersBySeller(sellerID)
}

func (s *Service) ConfirmOrder(sellerID uint, id uint) error {

	order, err := s.Repo.FindOrderByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	if !order.ContainsSeller(sellerID) {
		return errors.New("unauthorized")
	}

	if order.Status != OrderPending {
		return errors.New("only pending orders can be confirmed")
	}

	order.Status = OrderConfirmed

	return s.Repo.SaveOrder(order)
}

func (s *Service) RejectOrder(sellerID uint, id uint) error {

	order, err := s.Repo.FindOrderByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	if !order.ContainsSeller(sellerID) {
		return errors.New("unauthorized")
	}

	if order.Status != OrderPending {
		return errors.New("only pending orders can be rejected")
	}

	if err := restoreOrderInventory(order); err != nil {
		return err
	}

	order.Status = OrderRejected

	return s.Repo.SaveOrder(order)
}

func (s *Service) UpdateOrderStatus(
	sellerID uint,
	id uint,
	status OrderStatus,
) error {
	order, err := s.Repo.FindOrderByID(id)
	if err != nil {
		return errors.New("order not found")
	}

	if !order.ContainsSeller(sellerID) {
		return errors.New("unauthorized")
	}

	if !isValidSellerStatusTransition(order.Status, status) {
		return errors.New("invalid order status transition")
	}

	if status == OrderRejected {
		if err := restoreOrderInventory(order); err != nil {
			return err
		}
	}

	order.Status = status

	return s.Repo.SaveOrder(order)
}

func (s *Service) CancelOrder(
	userID uint,
	orderID uint,
) error {

	order, err := s.Repo.FindOrderByID(orderID)
	if err != nil {
		return errors.New("order not found")
	}

	if order.UserID != userID {
		return errors.New("unauthorized")
	}

	if order.Status == OrderCancelled {
		return errors.New("order already cancelled")
	}

	if order.Status == OrderRejected {
		return errors.New("rejected order cannot be cancelled")
	}

	if !isBuyerCancellableStatus(order.Status) {
		return errors.New("order cannot be cancelled after fulfillment has started")
	}

	if err := restoreOrderInventory(order); err != nil {
		return err
	}

	order.Status = OrderCancelled

	return s.Repo.SaveOrder(order)
}

func isBuyerCancellableStatus(status OrderStatus) bool {
	return status == OrderPending || status == OrderConfirmed
}

func isValidSellerStatusTransition(
	current OrderStatus,
	next OrderStatus,
) bool {
	allowed := map[OrderStatus][]OrderStatus{
		OrderPending: {
			OrderConfirmed,
			OrderRejected,
		},
		OrderConfirmed: {
			OrderPacked,
		},
		OrderPacked: {
			OrderOutForDelivery,
		},
		OrderOutForDelivery: {
			OrderDelivered,
		},
	}

	for _, allowedNext := range allowed[current] {
		if next == allowedNext {
			return true
		}
	}

	return false
}

func restoreCartInventory(items []CartItemResponse) {
	for _, item := range items {
		_ = RestoreInventory(item.ProductID, item.Quantity)
	}
}

func restoreOrderInventory(order *Order) error {
	for _, item := range order.Items {
		if err := RestoreInventory(item.ProductID, item.Quantity); err != nil {
			return errors.New("failed to restore inventory")
		}
	}

	return nil
}
