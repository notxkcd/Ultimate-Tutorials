package auth

import (
	"database/sql"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetByEmail(email string) (User, error) {
	var u User
	query := `SELECT id, email, password_hash, role FROM users WHERE email = $1`
	err := s.db.QueryRow(query, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role)
	return u, err
}

func (s *PostgresStore) Create(email, passwordHash string) (User, error) {
	var u User
	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, role`
	err := s.db.QueryRow(query, email, passwordHash).Scan(&u.ID, &u.Email, &u.Role)
	return u, err
}
