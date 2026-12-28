package postgres

import (
	"database/sql/driver"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func GetConnector(dsn string) (driver.Connector, error) {
	pgxConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	if _, set := pgxConfig.RuntimeParams["timezone"]; !set {
		pgxConfig.RuntimeParams["timezone"] = "UTC"
	}

	pgxConnector := stdlib.GetConnector(*pgxConfig)
	return pgxConnector, nil
}
