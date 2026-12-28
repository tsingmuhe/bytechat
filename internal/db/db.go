package db

import (
	"database/sql"
	"sync"

	"github.com/tsingmuhe/bytechat/internal/db/postgres"
)

var pool *sql.DB
var openDBOnce sync.Once

func OpenDB(dsn string) {
	openDBOnce.Do(func() {
		c, err := postgres.GetConnector(dsn)
		if err != nil {
			panic(err)
		}
		pool = sql.OpenDB(c)
	})
}
