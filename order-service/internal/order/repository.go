package order

import "gorm.io/gorm"

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateOrder(order *Order) error {
	return r.DB.Create(order).Error
}

func (r *Repository) FindOrdersByUser(userID uint) ([]Order, error) {
	var orders []Order

	err := r.DB.
		Preload("SubOrders").
		Preload("SubOrders.Items").
		Where("user_id = ?", userID).
		Order("created_at desc").
		Find(&orders).Error

	return orders, err
}

func (r *Repository) FindOrderByID(id uint) (*Order, error) {
	var order Order

	err := r.DB.
		Preload("SubOrders").
		Preload("SubOrders.Items").
		First(&order, id).Error

	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (r *Repository) FindSubOrdersBySeller(sellerID uint) ([]SubOrder, error) {
	var subOrders []SubOrder

	err := r.DB.
		Preload("Items").
		Preload("Order").
		Where("seller_id = ?", sellerID).
		Order("created_at desc").
		Find(&subOrders).Error

	return subOrders, err
}

func (r *Repository) FindSubOrderByID(id uint) (*SubOrder, error) {
	var subOrder SubOrder

	err := r.DB.
		Preload("Items").
		Preload("Order").
		First(&subOrder, id).Error

	if err != nil {
		return nil, err
	}

	return &subOrder, nil
}

func (r *Repository) SaveOrder(order *Order) error {
	return r.DB.Save(order).Error
}

func (r *Repository) SaveSubOrder(subOrder *SubOrder) error {
	return r.DB.Save(subOrder).Error
}

func (r *Repository) WithTx(tx *gorm.DB) *Repository {
	return &Repository{
		DB: tx,
	}
}
