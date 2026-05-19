package order

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	gorm.Model

	UserID uint `gorm:"index"`

	AddressID uint

	FullName string
	Phone    string

	AddressLine1 string
	AddressLine2 string
	Landmark     string
	City         string
	State        string
	Country      string
	Pincode      string

	Status OrderStatus `gorm:"type:varchar(40);default:'PENDING'"`

	TotalAmount float64

	SubOrders []SubOrder `gorm:"foreignKey:OrderID"`
}

type SubOrder struct {
	gorm.Model

	OrderID  uint  `gorm:"index"`
	Order    Order `json:"-"`
	SellerID uint  `gorm:"index"`

	Status OrderStatus `gorm:"type:varchar(40);default:'PENDING'"`

	ShippingAddressID uint

	FullName string
	Phone    string

	AddressLine1 string
	AddressLine2 string
	Landmark     string
	City         string
	State        string
	Country      string
	Pincode      string

	Subtotal    float64
	DeliveryFee float64

	DeliveryOTPHash       string
	DeliveryOTPExpiresAt  *time.Time
	DeliveryOTPVerifiedAt *time.Time

	Items []OrderItem `gorm:"foreignKey:SubOrderID"`
}

type OrderItem struct {
	gorm.Model

	SubOrderID uint `gorm:"index"`

	ProductID uint

	ProductName  string
	ProductImage string

	Quantity int
	Price    float64
	Subtotal float64
}
