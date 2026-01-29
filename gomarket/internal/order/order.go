package order

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/user/gomarket/internal/catalog"
)

type Order struct {
	ID     int     `json:"id"`
	UserID int     `json:"user_id"`
	Total  float64 `json:"total"`
	Status string  `json:"status"`
}

type Service struct {
	db           *sql.DB
	catalogStore catalog.Store
}

func NewService(db *sql.DB, cs catalog.Store) *Service {
	return &Service{db: db, catalogStore: cs}
}

func (s *Service) PlaceOrder(ctx context.Context, userID int, productID int) (Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback()

	p, err := s.catalogStore.Get(productID)
	if err != nil {
		return Order{}, err
	}
	if p.Stock <= 0 {
		return Order{}, fmt.Errorf("out of stock")
	}

	_, err = tx.ExecContext(ctx, "UPDATE products SET stock = stock - 1 WHERE id = $1", productID)
	if err != nil {
		return Order{}, err
	}

	var o Order
	query := `INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id`
	err = tx.QueryRowContext(ctx, query, userID, p.Price, "pending").Scan(&o.ID)
	if err != nil {
		return Order{}, err
	}

	if err := tx.Commit(); err != nil {
		return Order{}, err
	}

	go s.processOrder(o.ID)

	o.UserID = userID
	o.Total = p.Price
	o.Status = "pending"
	return o, nil
}

func (s *Service) processOrder(orderID int) {
	log.Printf("Background: Processing order #%d", orderID)
}
