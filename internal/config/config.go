package config

import (
	"database/sql"

	"github.com/gentcod/db-admin/internal/db"
	"github.com/gentcod/db-admin/internal/db/mysql"
	"github.com/gentcod/db-admin/internal/pkg/logger"
)

type AppConfig struct {
	db.Querier
	conn   *sql.DB
	Logger *logger.Logger
}

var Cfg AppConfig

func NewConfig(conn *sql.DB, driver string) AppConfig {
	var querier db.Querier
	if driver == "mysql" {
		querier = mysql.New(conn)
	} else {
		querier = db.New(conn)
	}

	return AppConfig{
		conn:    conn,
		Querier: querier,
		Logger:  logger.NewLogger(),
	}
}
