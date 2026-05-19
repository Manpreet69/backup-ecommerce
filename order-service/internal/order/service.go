package order

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"sort"
	"time"
)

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

	publishOrderCreatedNotification(userID, order)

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

	order, err := s.createOrderFromItems(
		userID,
		token,
		req.AddressID,
		[]CartItemResponse{item},
	)
	if err != nil {
		return nil, err
	}

	publishOrderCreatedNotification(userID, order)

	return order, nil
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
	itemsBySeller := groupItemsBySeller(items)
	sellerIDs := sortedSellerIDs(itemsBySeller)

	for _, sellerID := range sellerIDs {
		subOrder := SubOrder{
			SellerID:          sellerID,
			Status:            OrderPending,
			ShippingAddressID: selectedAddress.ID,
			FullName:          selectedAddress.FullName,
			Phone:             selectedAddress.Phone,
			AddressLine1:      selectedAddress.AddressLine1,
			AddressLine2:      selectedAddress.AddressLine2,
			Landmark:          selectedAddress.Landmark,
			City:              selectedAddress.City,
			State:             selectedAddress.State,
			Country:           selectedAddress.Country,
			Pincode:           selectedAddress.Pincode,
		}

		for _, item := range itemsBySeller[sellerID] {
			subtotal := float64(item.Quantity) * item.Price

			subOrder.Items = append(subOrder.Items, OrderItem{
				ProductID: item.ProductID,

				ProductName:  item.ProductName,
				ProductImage: item.ProductImage,

				Quantity: item.Quantity,
				Price:    item.Price,
				Subtotal: subtotal,
			})

			subOrder.Subtotal += subtotal
			total += subtotal
		}

		order.SubOrders = append(order.SubOrders, subOrder)
	}

	order.TotalAmount = total

	return order
}

func groupItemsBySeller(items []CartItemResponse) map[uint][]CartItemResponse {
	groupedItems := make(map[uint][]CartItemResponse)

	for _, item := range items {
		groupedItems[item.SellerID] = append(groupedItems[item.SellerID], item)
	}

	return groupedItems
}

func sortedSellerIDs(itemsBySeller map[uint][]CartItemResponse) []uint {
	sellerIDs := make([]uint, 0, len(itemsBySeller))

	for sellerID := range itemsBySeller {
		sellerIDs = append(sellerIDs, sellerID)
	}

	sort.Slice(sellerIDs, func(i, j int) bool {
		return sellerIDs[i] < sellerIDs[j]
	})

	return sellerIDs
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

func (s *Service) GetSellerOrders(sellerID uint) ([]SubOrder, error) {
	return s.Repo.FindSubOrdersBySeller(sellerID)
}

func (s *Service) ConfirmOrder(sellerID uint, id uint) error {

	subOrder, err := s.Repo.FindSubOrderByID(id)
	if err != nil {
		return errors.New("suborder not found")
	}

	if subOrder.SellerID != sellerID {
		return errors.New("unauthorized")
	}

	if subOrder.Status != OrderPending {
		return errors.New("only pending suborders can be confirmed")
	}

	subOrder.Status = OrderConfirmed

	if err := s.Repo.SaveSubOrder(subOrder); err != nil {
		return err
	}

	return s.refreshParentOrderStatus(subOrder.OrderID)
}

func (s *Service) RejectOrder(sellerID uint, id uint) error {

	subOrder, err := s.Repo.FindSubOrderByID(id)
	if err != nil {
		return errors.New("suborder not found")
	}

	if subOrder.SellerID != sellerID {
		return errors.New("unauthorized")
	}

	if subOrder.Status != OrderPending {
		return errors.New("only pending suborders can be rejected")
	}

	if err := restoreSubOrderInventory(subOrder); err != nil {
		return err
	}

	subOrder.Status = OrderRejected

	if err := s.Repo.SaveSubOrder(subOrder); err != nil {
		return err
	}

	return s.refreshParentOrderStatus(subOrder.OrderID)
}

func (s *Service) UpdateOrderStatus(
	sellerID uint,
	id uint,
	status OrderStatus,
) error {
	subOrder, err := s.Repo.FindSubOrderByID(id)
	if err != nil {
		return errors.New("suborder not found")
	}

	if subOrder.SellerID != sellerID {
		return errors.New("unauthorized")
	}

	if !isValidSellerStatusTransition(subOrder.Status, status) {
		return errors.New("invalid suborder status transition")
	}

	switch status {
	case OrderRejected:
		if err := restoreSubOrderInventory(subOrder); err != nil {
			return err
		}
	case OrderOutForDelivery:
		if err := prepareDeliveryOTP(subOrder); err != nil {
			return err
		}
	}

	subOrder.Status = status

	if err := s.Repo.SaveSubOrder(subOrder); err != nil {
		return err
	}

	return s.refreshParentOrderStatus(subOrder.OrderID)
}

func (s *Service) DeliverOrder(
	userID uint,
	id uint,
	otp string,
) error {
	subOrder, err := s.Repo.FindSubOrderByID(id)
	if err != nil {
		return errors.New("suborder not found")
	}

	if subOrder.Order.UserID != userID {
		return errors.New("unauthorized")
	}

	if subOrder.Status != OrderOutForDelivery {
		return errors.New("only out for delivery suborders can be delivered")
	}

	if err := verifyDeliveryOTP(subOrder, otp); err != nil {
		return err
	}

	now := time.Now()
	subOrder.DeliveryOTPVerifiedAt = &now
	subOrder.Status = OrderDelivered

	if err := s.Repo.SaveSubOrder(subOrder); err != nil {
		return err
	}

	if err := s.refreshParentOrderStatus(subOrder.OrderID); err != nil {
		return err
	}

	order, err := s.Repo.FindOrderByID(subOrder.OrderID)
	if err != nil {
		return nil
	}

	if order.Status == OrderDelivered {
		publishOrderDeliveredNotification(userID, order)
	}

	return nil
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

	for index := range order.SubOrders {
		subOrder := &order.SubOrders[index]
		if subOrder.Status == OrderCancelled || subOrder.Status == OrderRejected {
			continue
		}

		if !isBuyerCancellableStatus(subOrder.Status) {
			return errors.New("order cannot be cancelled after fulfillment has started")
		}
	}

	for index := range order.SubOrders {
		subOrder := &order.SubOrders[index]
		if subOrder.Status == OrderCancelled || subOrder.Status == OrderRejected {
			continue
		}

		if err := restoreSubOrderInventory(subOrder); err != nil {
			return err
		}

		subOrder.Status = OrderCancelled
		if err := s.Repo.SaveSubOrder(subOrder); err != nil {
			return err
		}
	}

	return s.refreshParentOrderStatus(order.ID)
}

func (s *Service) CancelSubOrder(
	userID uint,
	subOrderID uint,
) error {
	subOrder, err := s.Repo.FindSubOrderByID(subOrderID)
	if err != nil {
		return errors.New("suborder not found")
	}

	if subOrder.Order.UserID != userID {
		return errors.New("unauthorized")
	}

	if subOrder.Status == OrderCancelled {
		return errors.New("suborder already cancelled")
	}

	if subOrder.Status == OrderRejected {
		return errors.New("rejected suborder cannot be cancelled")
	}

	if !isBuyerCancellableStatus(subOrder.Status) {
		return errors.New("suborder cannot be cancelled after fulfillment has started")
	}

	if err := restoreSubOrderInventory(subOrder); err != nil {
		return err
	}

	subOrder.Status = OrderCancelled
	if err := s.Repo.SaveSubOrder(subOrder); err != nil {
		return err
	}

	return s.refreshParentOrderStatus(subOrder.OrderID)
}

func isBuyerCancellableStatus(status OrderStatus) bool {
	return status == OrderPending || status == OrderConfirmed
}

func isValidSellerStatusTransition(
	current OrderStatus,
	next OrderStatus,
) bool {
	var allowed = map[OrderStatus][]OrderStatus{
		OrderPending: {
			OrderConfirmed,
			OrderRejected,
			OrderCancelled,
		},

		OrderConfirmed: {
			OrderPacked,
			OrderCancelled,
		},

		OrderPacked: {
			OrderAgentAssigned,
			OrderCancelled,
		},

		OrderAgentAssigned: {
			OrderShipped,
		},

		OrderShipped: {
			OrderOutForDelivery,
		},

		OrderOutForDelivery: {
			OrderDelivered,
		},

		OrderDelivered: {},
		OrderRejected:  {},
		OrderCancelled: {},
	}

	for _, allowedNext := range allowed[current] {
		if next == allowedNext {
			return true
		}
	}

	return false
}

func prepareDeliveryOTP(subOrder *SubOrder) error {
	otp, err := generateDeliveryOTP()
	if err != nil {
		return errors.New("failed to generate delivery otp")
	}

	expiresAt := time.Now().Add(10 * time.Minute)
	subOrder.DeliveryOTPHash = hashDeliveryOTP(otp)
	subOrder.DeliveryOTPExpiresAt = &expiresAt
	subOrder.DeliveryOTPVerifiedAt = nil

	if err := SendDeliveryOTPSMS(subOrder.Phone, otp); err != nil {
		return fmt.Errorf("failed to send delivery otp: %w", err)
	}

	return nil
}

func verifyDeliveryOTP(subOrder *SubOrder, otp string) error {
	if subOrder.DeliveryOTPHash == "" || subOrder.DeliveryOTPExpiresAt == nil {
		return errors.New("delivery otp not generated")
	}

	if time.Now().After(*subOrder.DeliveryOTPExpiresAt) {
		return errors.New("delivery otp expired")
	}

	if hashDeliveryOTP(otp) != subOrder.DeliveryOTPHash {
		return errors.New("invalid delivery otp")
	}

	return nil
}

func generateDeliveryOTP() (string, error) {
	var b [3]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	n := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return fmt.Sprintf("%06d", n%1000000), nil
}

func hashDeliveryOTP(otp string) string {
	sum := sha256.Sum256([]byte(otp))
	return hex.EncodeToString(sum[:])
}

func publishOrderCreatedNotification(userID uint, order *Order) {
	profile, err := FetchUserProfile(userID)
	if err != nil {
		log.Println("failed to fetch user profile for order created email:", err)
		return
	}

	if err := PublishOrderCreatedEmail(profile, order); err != nil {
		log.Println("failed to publish order created email:", err)
	}
}

func publishOrderDeliveredNotification(userID uint, order *Order) {
	profile, err := FetchUserProfile(userID)
	if err != nil {
		log.Println("failed to fetch user profile for order delivered email:", err)
		return
	}

	if err := PublishOrderDeliveredEmail(profile, order); err != nil {
		log.Println("failed to publish order delivered email:", err)
	}
}

func restoreCartInventory(items []CartItemResponse) {
	for _, item := range items {
		_ = RestoreInventory(item.ProductID, item.Quantity)
	}
}

func restoreSubOrderInventory(subOrder *SubOrder) error {
	for _, item := range subOrder.Items {
		if err := RestoreInventory(item.ProductID, item.Quantity); err != nil {
			return errors.New("failed to restore inventory")
		}
	}

	return nil
}

func (s *Service) refreshParentOrderStatus(orderID uint) error {
	order, err := s.Repo.FindOrderByID(orderID)
	if err != nil {
		return errors.New("order not found")
	}

	order.Status = deriveParentOrderStatus(order.SubOrders)

	return s.Repo.SaveOrder(order)
}

func deriveParentOrderStatus(subOrders []SubOrder) OrderStatus {
	if len(subOrders) == 0 {
		return OrderPending
	}

	statusCounts := make(map[OrderStatus]int)
	for _, subOrder := range subOrders {
		statusCounts[subOrder.Status]++
	}

	if len(statusCounts) == 1 {
		return subOrders[0].Status
	}

	cancelledCount := statusCounts[OrderCancelled] + statusCounts[OrderRejected]
	if cancelledCount > 0 {
		if cancelledCount == len(subOrders) {
			return OrderCancelled
		}

		return OrderPartiallyCancelled
	}

	if statusCounts[OrderDelivered] > 0 ||
		statusCounts[OrderOutForDelivery] > 0 ||
		statusCounts[OrderShipped] > 0 {
		return OrderPartiallyShipped
	}

	if statusCounts[OrderAgentAssigned] > 0 || statusCounts[OrderPacked] > 0 {
		return OrderPacked
	}

	if statusCounts[OrderConfirmed] > 0 {
		return OrderPartiallyConfirmed
	}

	return OrderPending
}
