package usecase

import (
	"TestTask2/internal/domain"
	"context"
)

package usecase

import (
"TestTask2/internal/domain"
"context"
)

type TaskRepository interface {
	CreateTask(
		ctx context.Context,
		tkc domain.TaskToCreate,
	) (domain.Task, error)

	UpdateTask(
		ctx context.Context,
		ta domain.TaskPatch,
		taskID int32,
		userID int32,
	) (domain.Task, error)

	GetTasksWithPagination(
		ctx context.Context,
		pag domain.GetTasksPaginate,
	) ([]*domain.Task, error)

	CreateComment(
		ctx context.Context,
		user domain.User,
		taskID int32,
		comment string,
	) (domain.Comment, error)

	GetComments(
		ctx context.Context,
		taskID int32,
	) ([]*domain.Comment, error)

	CreateEvent(
		ctx context.Context,
		task domain.Task,
		typ string,
		userID int32,
	) error

	GetEvents(
		ctx context.Context,
		taskID int32,
	) ([]*domain.TaskEvent, error)
}

type TaskUC struct {
	taskRepo TaskRepository
}

func (uc *TaskUC) CreateTask(ctx context.Context, task domain.TaskToCreate) (domain.Task, error) {

}

func (uc *TaskUC) GetTasks(ctx context.Context, pag domain.GetTasksPaginate) ([]*domain.TaskWithComments, error) {

}

func (uc *TaskUC) UpdateTask(ctx context.Context, task domain.TaskPatch, taskID, userID int32) (domain.Task, error) {

}

func (uc *TaskUC) CreateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error) {

}

func (uc *TaskUC) GetHistory(ctx context.Context, taskID int32) ([]*domain.TaskEvent, error) {

}
