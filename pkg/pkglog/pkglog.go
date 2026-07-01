package pkglog

import (
	"context"
	"log/slog"
)

func GetLoggerFromContext(ctx context.Context) slog.Logger {
	return *ctx.Value("log").(*slog.Logger)
}
