package http

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"context"
	"log/slog"
	"net/http"
	"time"
)

type TaskUC interface {
	CreateTask(ctx context.Context, task domain.TaskToCreate) (domain.Task, error)
	GetTasks(ctx context.Context, pag domain.GetTasksPaginate) ([]*domain.TaskWithComments, error)
	UpdateTask(ctx context.Context, task domain.TaskPatch, taskID, userID int32) (domain.Task, error)
	CreateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error)
	GetHistory(ctx context.Context, taskID int32) ([]*domain.TaskEvent, error)
}

type TeamUC interface {
	CreateTeam(ctx context.Context, team domain.Team) (domain.Team, error)
	GetTeamsByUserID(ctx context.Context, userID int32) ([]*domain.Team, error)
	InviteUser(ctx context.Context, userID, teamID, adminID int32) error
}

type UserUC interface {
	RegisterUser(ctx context.Context, usr domain.UserToCreate) error
	LoginUser(ctx context.Context, usr domain.UnauthorizedUser) (domain.JWTTokens, error)
	Refresh(ctx context.Context, rt string) (domain.JWTTokens, error)
}

type Server struct {
	srv    *http.Server
	log    slog.Logger
	taskUC TaskUC
	teamUC TeamUC
	userUC UserUC
}

func NewServer(log slog.Logger, taskUC TaskUC, teamUC TeamUC, userUC UserUC) Server {
	srv := Server{
		srv:    nil,
		log:    log,
		taskUC: taskUC,
		teamUC: teamUC,
		userUC: userUC,
	}

	s := &http.Server{
		Addr:         config.CfgHolder.Get().HTTP.Port,
		Handler:      srv.router(),
		ReadTimeout:  time.Second * time.Duration(config.CfgHolder.Get().HTTP.ReadTimeout),
		WriteTimeout: time.Second * time.Duration(config.CfgHolder.Get().HTTP.WriteTimeout),
	}

	srv.srv = s

	return srv
}

func (srv *Server) ListenAndServe(ctx context.Context) error {
	return srv.srv.ListenAndServe()
}

func (srv *Server) Shutdown(ctx context.Context) error {
	return srv.srv.Shutdown(ctx)
}
