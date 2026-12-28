package db

import (
	"context"
)

const createUser = `
INSERT INTO im.users (
  username, password, create_at, update_at
) VALUES (
  $1, $2, $3, $4
)
RETURNING id
`

type CreateUserParams struct {
	Username string
	Password string
	CreateAt int64
	UpdateAt int64
}

func CreateUser(ctx context.Context, arg CreateUserParams) (int64, error) {
	row := pool.QueryRowContext(ctx, createUser, arg.Username, arg.Password, arg.CreateAt, arg.UpdateAt)
	var id int64
	err := row.Scan(&id)
	return id, err
}

const deleteUser = `
DELETE FROM im.users
WHERE id = $1
`

func DeleteUser(ctx context.Context, id int64) error {
	_, err := pool.ExecContext(ctx, deleteUser, id)
	return err
}

const updateUser = `
UPDATE im.users
  set password = $2,
WHERE id = $1
`

type UpdateUserParams struct {
	ID       int64
	Password string
}

func UpdateAuthor(ctx context.Context, arg UpdateUserParams) error {
	_, err := pool.ExecContext(ctx, updateUser, arg.ID, arg.Password)
	return err
}

const getUser = `
SELECT id, username, password, create_at, update_at FROM im.users
WHERE id = $1 LIMIT 1
`

func GetUser(ctx context.Context, id int64) (*User, error) {
	rows, err := pool.QueryContext(ctx, getUser, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	if rows.Next() {
		var item User
		if err := rows.Scan(&item.ID, &item.Username, &item.Password, &item.CreateAt, &item.UpdateAt); err != nil {
			return nil, err
		}
		return &item, nil
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}

const listUsers = `
SELECT id, username, password, create_at, update_at FROM im.users
ORDER BY id
`

func ListUsers(ctx context.Context) ([]*User, error) {
	rows, err := pool.QueryContext(ctx, listUsers)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var items []*User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.CreateAt, &user.UpdateAt); err != nil {
			return nil, err
		}
		items = append(items, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
