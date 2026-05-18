package order

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

type CartItemResponse struct {
	ProductID uint `json:"product_id"`
	SellerID  uint `json:"seller_id"`

	ProductName  string `json:"title"`
	ProductImage string `json:"image_url"`

	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type AddressResponse struct {
	ID uint `json:"id"`

	FullName string `json:"full_name"`
	Phone    string `json:"phone"`

	AddressLine1 string `json:"address_line1"`
	AddressLine2 string `json:"address_line2"`
	Landmark     string `json:"landmark"`
	City         string `json:"city"`
	State        string `json:"state"`
	Country      string `json:"country"`
	Pincode      string `json:"pincode"`
}

type UserProfileResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
}

type InventoryResponse struct {
	ProductID uint `json:"product_id"`
	Stock     int  `json:"stock"`
}

type ProductResponse struct {
	ID        uint     `json:"id"`
	SellerID  uint     `json:"seller_id"`
	Title     string   `json:"title"`
	Price     float64  `json:"price"`
	Stock     int      `json:"stock"`
	ImageURLs []string `json:"image_urls"`
}

type BulkProductsResponse struct {
	Data []ProductResponse `json:"data"`
}

func cartItemFromProduct(product ProductResponse, quantity int) CartItemResponse {
	image := ""
	if len(product.ImageURLs) > 0 {
		image = product.ImageURLs[0]
	}

	return CartItemResponse{
		ProductID:    product.ID,
		SellerID:     product.SellerID,
		ProductName:  product.Title,
		ProductImage: image,
		Quantity:     quantity,
		Price:        product.Price,
	}
}

func FetchCartItems(token string) ([]CartItemResponse, error) {

	url := fmt.Sprintf(
		"%s/api/v1/cart",
		os.Getenv("CART_SERVICE_URL"),
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to fetch cart")
	}

	var result struct {
		Data struct {
			Items []CartItemResponse `json:"items"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data.Items, nil
}

func FetchProduct(token string, productID uint) (*ProductResponse, error) {
	url := fmt.Sprintf(
		"%s/api/v1/buyer/products/bulk",
		os.Getenv("PRODUCT_SERVICE_URL"),
	)

	payload := map[string][]uint{
		"product_ids": []uint{productID},
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to fetch product")
	}

	var result BulkProductsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	for _, product := range result.Data {
		if product.ID == productID {
			return &product, nil
		}
	}

	return nil, fmt.Errorf("product not found")
}

func FetchUserAddresses(
	token string,
) ([]AddressResponse, error) {

	url := fmt.Sprintf(
		"%s/api/v1/user/address",
		os.Getenv("USER_SERVICE_URL"),
	)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to fetch addresses")
	}

	var result struct {
		Data []AddressResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Data, nil
}

func FetchUserProfile(userID uint) (*UserProfileResponse, error) {
	url := fmt.Sprintf(
		"%s/api/v1/internal/users/%d",
		os.Getenv("USER_SERVICE_URL"),
		userID,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to fetch user profile")
	}

	var result struct {
		Data UserProfileResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

func FetchInventory(
	productID uint,
) (*InventoryResponse, error) {

	url := fmt.Sprintf(
		"%s/api/v1/internal/products/%d/inventory",
		os.Getenv("PRODUCT_SERVICE_URL"),
		productID,
	)

	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("failed to fetch inventory")
	}

	var result struct {
		Data InventoryResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result.Data, nil
}

func ReduceInventory(
	productID uint,
	quantity int,
) error {

	url := fmt.Sprintf(
		"%s/api/v1/internal/products/%d/reduce-stock",
		os.Getenv("PRODUCT_SERVICE_URL"),
		productID,
	)

	body := map[string]int{
		"quantity": quantity,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest(
		"PATCH",
		url,
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to reduce stock")
	}

	return nil
}

func RestoreInventory(
	productID uint,
	quantity int,
) error {

	url := fmt.Sprintf(
		"%s/api/v1/internal/products/%d/restore-stock",
		os.Getenv("PRODUCT_SERVICE_URL"),
		productID,
	)

	body := map[string]int{
		"quantity": quantity,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest(
		"PATCH",
		url,
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to restore stock")
	}

	return nil
}

func ClearCart(token string) error {
	url := fmt.Sprintf(
		"%s/api/v1/cart",
		os.Getenv("CART_SERVICE_URL"),
	)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("failed to clear cart")
	}

	return nil
}

func SendDeliveryOTPSMS(phone string, otp string) error {
	url := fmt.Sprintf(
		"%s/sms/send",
		messageServiceURL(),
	)

	payload := map[string]interface{}{
		"to":       phone,
		"template": "otp",
		"data": map[string]string{
			"otp": otp,
		},
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := httpClient.Post(
		url,
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to send delivery otp: %s", string(body))
	}

	return nil
}

func messageServiceURL() string {
	if url := os.Getenv("MESSAGE_SERVICE_URL"); url != "" {
		return url
	}

	return "http://message-service:3002"
}
