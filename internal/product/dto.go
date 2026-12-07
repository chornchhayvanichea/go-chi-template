package product

import "time"

type CreateProductRequest struct {
	Name        string `json:"name" validate:"required,max=255"`
	Quantity    int32  `json:"quantity" validate:"gte=0"`
	Description string `json:"description" validate:"max=1000"`
	Status      string `json:"status" validate:"required,oneof=active inactive draft"`
	Price       int64  `json:"price" validate:"gt=0"`
}

type ProductResponse struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Quantity    int32     `json:"quantity"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Price       int64     `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
