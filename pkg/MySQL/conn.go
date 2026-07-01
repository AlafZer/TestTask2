package MySQL

import (
	"TestTask2/internal/config"
	"context"
	"database/sql"
	"time"

	"github.com/cinar/resile"
	_ "github.com/go-sql-driver/mysql"
)

func ConnectToMySQL(ctx context.Context) (*sql.DB, error) {
	return resile.Do(ctx, func(ctx context.Context) (*sql.DB, error) {
		return sql.Open("mysql", config.CfgHolder.Get().MySQL.DSN)
	}, resile.WithMaxDelay(15*time.Second),
		resile.WithMaxAttempts(4))
}
