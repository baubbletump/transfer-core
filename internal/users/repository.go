package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func (r *Repository) NewUser(ctx context.Context, user UserRequest) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.pool.QueryRow(ctx, `
		INSERT INTO transfer.users (name, surname, patronymic, birthday)
		VALUES
		($1, $2, $3, $4)
		RETURNING id
	`, user.Name, user.Surname, user.Patronymic, user.Birthday).Scan(&id)

	if err != nil {
		return uuid.UUID{}, fmt.Errorf("creating user: %w", err)
	}

	return id, nil
}

func (r *Repository) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	err := r.pool.QueryRow(ctx, `
	SELECT 
		id, 
		name, 
		surname, 
		patronymic, 
		birthday, 
		deleted_at, 
		created_at, 
		updated_at 
	FROM transfer.users
	WHERE id = $1 AND deleted_at IS NULL`, id).Scan(
		&user.ID,
		&user.Name,
		&user.Surname,
		&user.Patronymic,
		&user.Birthday,
		&user.DeletedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("user get: %w", err)
	}

	return &user, nil
}

// Мне уже не нравится выгрузка полного списка, а если пользователей ~1кк?
// тогда памяти не хватит, нужен ли этот метод вообще или только для статистики?
// но тогда статистику можно сразу запросом сделать, пока думаем
// func (r *Repository) GetUserList(ctx context.Context, id uuid.UUID) ([]User, error) {
// 	rows, err := r.pool.Query(ctx, `
// 	SELECT
// 		id,
// 		name,
// 		surname,
// 		patronymic,
// 		birthday,
// 		deleted_at,
// 		created_at,
// 		updated_at
// 	FROM transfer.user
// 	WHERE deleted_at IS NULL`)

// 	if err != nil {
// 		return nil, fmt.Errorf("query users: %w", err)
// 	}
// 	defer rows.Close()

// 	users := make([]User, 0)

// 	for rows.Next() {
// 		var user User
// 		err := rows.Scan(
// 			&user.ID,
// 			&user.Name,
// 			&user.Patronymic,
// 			&user.Birthday,
// 			&user.DeletedAt,
// 			&user.CreatedAt,
// 			&user.UpdatedAt,
// 		)
// 		if err != nil {
// 			return nil, fmt.Errorf("scane user: %w", err)
// 		}
// 		users = append(users, user)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("rows users iteration: %w", err)
// 	}

// 	return users, nil
// }
