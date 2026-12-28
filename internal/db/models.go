package db

import "database/sql"

type User struct {
	ID       int64
	Username string
	Password sql.NullString
	CreateAt int64
	UpdateAt int64
}
