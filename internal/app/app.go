package app

import (
	"TestTask2/internal/persistance/MySQL/sqlc"
	"TestTask2/internal/transport/http"
	"TestTask2/internal/usecase"
	"TestTask2/pkg/MySQL"
	"TestTask2/pkg/redis"
	"context"
	"log/slog"
	"os"

	"github.com/theartofdevel/logging"
	"golang.org/x/sync/errgroup"

	cache "TestTask2/internal/cache/redis"
	MySQL1 "TestTask2/internal/persistance/MySQL"
	rfRedis "TestTask2/internal/refresh_storing/redis"
)

type App struct {
}

func (app *App) Start(ctx context.Context) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource:   true,
		Level:       slog.LevelDebug,
		ReplaceAttr: nil,
	}))

	// DB & Redis
	conn, err := MySQL.ConnectToMySQL(ctx)
	if err != nil {
		logger.Error("Failed to connect to MySQL",
			logging.ErrAttr(err))
		return err
	}
	defer conn.Close()

	redisClient := redis.ConnectToRedis(ctx)
	defer redisClient.Close()

	// Repositories, Cache & sqlc
	q := sqlc.New(conn)
	taskRepo := MySQL1.NewTaskRepo(q)
	teamRepo := MySQL1.NewTeamRepo(q)
	userRepo := MySQL1.NewUsersRepo(q)

	c := cache.NewRedisRepo(redisClient)
	refreshRedis := rfRedis.NewRefreshRepo(redisClient)

	// Use cases
	taskUC := usecase.NewTaskUC(taskRepo, teamRepo, c)
	teamUC := usecase.NewTeamUC(teamRepo)
	userUC := usecase.NewUserUC(userRepo, refreshRedis)

	// Server
	srv := http.NewServer(*logger, taskUC, teamUC, userUC)

	g, gctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return srv.ListenAndServe(gctx)
	})

	done := make(chan error, 1)

	go func() {
		done <- g.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		logger.Info("context cancelled",
			logging.ErrAttr(err),
		)

		err = srv.Shutdown(ctx)
		if err != nil {
			return err
		}

		err = <-done
		if err != nil {
			return err
		}

		return ctx.Err()

	case err := <-done:
		if err != nil {
			logger.Error("server stopped with error",
				logging.ErrAttr(err),
			)
			return err
		}

		return nil
	}

}
