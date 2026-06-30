package MySQL

import (
	"TestTask2/internal/config"
	"context"
	"database/sql"
	"time"

	"github.com/cinar/resile"
)

func ConnectToMySQL(ctx context.Context) (*sql.DB, error) {
	return resile.Do(ctx, func(ctx context.Context) (*sql.DB, error) {
		return sql.Open("go-sql-driver/mysql", config.CfgHolder.Get().MySQL.DSN)
	}, resile.WithMaxDelay(15*time.Second),
		resile.WithMaxAttempts(4))
}
