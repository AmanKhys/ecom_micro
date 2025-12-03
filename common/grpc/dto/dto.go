package dto

import (
	"errors"
)

type Product struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int64   `json:"stock"`
}

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

var (
	ErrInvalidProductID = errors.New("invalid product id")
	InternalDBError     = errors.New("internal db error")

	ErrInvalidUserID = errors.New("invalid user id")
)
