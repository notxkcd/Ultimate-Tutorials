package todo

import (
	"database/sql"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Create(title string) Task {
	var t Task
	query := `INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, completed`
	err := s.db.QueryRow(query, title).Scan(&t.ID, &t.Title, &t.Completed)
	if err != nil {
		return Task{}
	}
	return t
}

func (s *PostgresStore) List() []Task {
	rows, err := s.db.Query(`SELECT id, title, completed FROM tasks`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var list []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed); err != nil {
			continue
		}
		list = append(list, t)
	}
	return list
}

func (s *PostgresStore) Get(id int) (Task, error) {
	var t Task
	query := `SELECT id, title, completed FROM tasks WHERE id = $1`
	err := s.db.QueryRow(query, id).Scan(&t.ID, &t.Title, &t.Completed)
	if err == sql.ErrNoRows {
		return Task{}, ErrNotFound
	}
	if err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s *PostgresStore) Delete(id int) error {
	res, err := s.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}
