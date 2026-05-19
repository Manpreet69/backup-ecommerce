package models

type UserRegisteredEvent struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type OTPEmailEvent struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

type VerificationEmailEvent struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Link  string `json:"link"`
}

type OrderEmailEvent struct {
	Name             string `json:"name"`
	Email            string `json:"email"`
	OrderID          string `json:"order_id"`
	TotalAmount      string `json:"total_amount"`
	Status           string `json:"status"`
	ShippingAddress  string `json:"shipping_address"`
	SellerSummary    string `json:"seller_summary"`
	InvoiceItemsHTML string `json:"invoice_items_html"`
	ItemsSummary     string `json:"items_summary"`
}
