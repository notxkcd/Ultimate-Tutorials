package catalog

import "errors"

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

var ErrNotFound = errors.New("product not found")

type Store interface {
	Create(p Product) (Product, error)
	List() ([]Product, error)
	Get(id int) (Product, error)
	UpdateStock(id int, change int) error
}
