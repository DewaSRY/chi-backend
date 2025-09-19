package postgres

import (
	"database/sql"
	"time"

	"github.com/DewaSRY/chi-backend/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *domain.User) error {
	query := `
	INSERT INTO users (email, name, password, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5) 
	RETURNING id`

	now := time.Now()
	user.CreateAt = now
	user.UpdateAt = now

	err := r.db.QueryRow(
		query,
		user.Email,
		user.Name,
		user.Password,
		now,
		now,
	).Scan(&user.Id)

	return err
}

func (r *userRepository) GetById(id int) (*domain.User, error) {
	user := &domain.User{}
	query := `
	SELECT id, email, name, created_at, updated_at
	FROM users WHERE id = $1`

	err := r.db.QueryRow(
		query, id,
	).Scan(
		&user.Id,
		&user.Email,
		&user.Name,
		&user.CreateAt,
		&user.UpdateAt,
	)

	if err == sql.ErrNoRows {
		return nil, domain.ErrUserNotFound
	}

	return user, nil
}

func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	user := &domain.User{}
	query := `
	SELECT id, email, name, password, created_at, updated_at
	FROM users 
		WHERE email = $1 AND deleted_at IS NOT NULL
	`

	err := r.db.QueryRow(query, email).Scan(
		&user.Id,
		&user.Email,
		&user.Name,
		&user.Password,
		&user.CreateAt,
		&user.UpdateAt,
	)

	if err == sql.ErrNoRows {
		return nil, domain.ErrUserNotFound
	}

	return user, err
}

func (r *userRepository) Update(user *domain.User) error {
	query := `
	UPDATE users 
	SET name = $1, updated_at = $2
	WHERE id = $3`
	user.UpdateAt = time.Now()
	_, err := r.db.Exec(
		query,
		user.Name,
		user.UpdateAt,
		user.Id,
	)
	return err
}

func (r *userRepository) Delete(id int) error {
	// query := `DELETE FROM users WHERE id = $1`
	query := `
	UPDATE users 
	SET deleted_at = $1
	WHERE id = $2`
	deletedAt := time.Now()

	_, err := r.db.Exec(query, deletedAt, id)
	return err
}
