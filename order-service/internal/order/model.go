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

	DeliveryOTPHash       string
	DeliveryOTPExpiresAt  *time.Time
	DeliveryOTPVerifiedAt *time.Time

	Items []OrderItem `gorm:"foreignKey:OrderID"`
}

type OrderItem struct {
	gorm.Model

	OrderID uint `gorm:"index"`

	ProductID uint
	SellerID  uint

	ProductName  string
	ProductImage string

	Quantity int
	Price    float64
	Subtotal float64
}

func (o Order) ContainsSeller(sellerID uint) bool {
	for _, item := range o.Items {
		if item.SellerID == sellerID {
			return true
		}
	}

	return false
}
