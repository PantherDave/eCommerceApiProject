package handler

import "time"

type ProductReq struct {
	Name         string  `json:"name""`
	Image        string  `json:"image"`
	Category     string  `json:"category"`
	Description  string  `json:"description"`
	Rating       int64   `json:"rating"`
	NumReviews   int64   `json:"numReviews"`
	Price        float64 `json:"price"`
	CountInStock int64   `json:"countInStock"`
}

type ProductRes struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name""`
	Image        string     `json:"image"`
	Category     string     `json:"category"`
	Description  string     `json:"description"`
	Rating       int64      `json:"rating"`
	NumReviews   int64      `json:"numReviews"`
	Price        float64    `json:"price"`
	CountInStock int64      `json:"countInStock"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    *time.Time `json:"updatedAt"`
}

type OrderReq struct {
	Items         []OrderItem `json:"items"`
	PaymentMethod string      `json:"paymentMethod"`
	TaxPrice      float64     `json:"taxPrice"`
	ShippingPrice float64     `json:"shippingPrice"`
	TotalPrice    float64     `json:"totalPrice"`
}

type OrderItem struct {
	Name      string  `json:"name"`
	Quantity  int64   `json:"quantity"`
	Image     string  `json:"image"`
	Price     float64 `json:"price"`
	ProductID int64   `json:"productId"`
}

type OrderRes struct {
	ID            int64       `json:"id"`
	Items         []OrderItem `json:"items"`
	PaymentMethod string      `json:"paymentMethod"`
	TaxPrice      float64     `json:"taxPrice"`
	ShippingPrice float64     `json:"shippingPrice"`
	TotalPrice    float64     `json:"totalPrice"`
	CreatedAt     time.Time   `json:"createdAt"`
	UpdatedAt     *time.Time  `json:"updatedAt"`
}
