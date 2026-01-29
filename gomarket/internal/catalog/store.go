package catalog

import (
	"database/sql"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Create(p Product) (Product, error) {
	query := `INSERT INTO products (name, description, price, stock) 
	          VALUES ($1, $2, $3, $4) RETURNING id`
	err := s.db.QueryRow(query, p.Name, p.Description, p.Price, p.Stock).Scan(&p.ID)
	return p, err
}

func (s *PostgresStore) List() ([]Product, error) {
	rows, err := s.db.Query(`SELECT id, name, description, price, stock FROM products`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (s *PostgresStore) Get(id int) (Product, error) {
	var p Product
	query := `SELECT id, name, description, price, stock FROM products WHERE id = $1`
	err := s.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
	if err == sql.ErrNoRows {
		return Product{}, ErrNotFound
	}
	return p, err
}

func (s *PostgresStore) UpdateStock(id int, change int) error {
	_, err := s.db.Exec(`UPDATE products SET stock = stock + $1 WHERE id = $2`, change, id)
	return err
}
