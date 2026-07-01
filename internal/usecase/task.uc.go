package usecase

import (
	"TestTask2/internal/domain"
	"TestTask2/pkg/pkglog"
	"context"
	"errors"

	"github.com/theartofdevel/logging"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, tkc domain.TaskToCreate) (int32, error)

	UpdateTask(ctx context.Context, ta domain.TaskPatch, taskID, userID int32) error

	GetTasksWithPagination(
		ctx context.Context,
		pag domain.GetTasksPaginate,
	) ([]*domain.Task, error)

	CreateComment(ctx context.Context, c domain.Comment) error

	GetComments(
		ctx context.Context,
		taskID int32,
	) ([]*domain.Comment, error)

	CreateEvent(ctx context.Context, task domain.Task, typ string, userID int32) error
	GetEvents(ctx context.Context, taskID int32) ([]*domain.TaskEvent, error)
	IsAssigneeOrCreator(ctx context.Context, userID, taskID int32) (bool, error)
	GetTaskByID(ctx context.Context, id int32) (domain.Task, error)
}

type TeamRepo interface {
	IsMember(ctx context.Context, teamID, userID int32) (bool, error)
	CheckUserAndAssigneeAreTeammates(ctx context.Context, userID1, userID2, teamID int32) (bool, error)
}

type TaskCacheRepository interface {
	Get(ctx context.Context, assigneeID, teamID, page int32, status string) ([]*domain.TaskWithComments, bool, error)
	Set(ctx context.Context, assigneeID, teamID, page int32, status string, tasks []*domain.TaskWithComments) error
	Delete(ctx context.Context, assigneeID, teamID int32) error
	DeleteByTeamID(ctx context.Context, teamID int32) error
}

type TaskUC struct {
	taskRepo TaskRepository
	teamRepo TeamRepo
	cache    TaskCacheRepository
}

func NewTaskUC(taskRepo TaskRepository, teamRepo TeamRepo, cache TaskCacheRepository) *TaskUC {
	return &TaskUC{taskRepo: taskRepo, teamRepo: teamRepo, cache: cache}
}

func (uc *TaskUC) CreateTask(ctx context.Context, t domain.TaskToCreate) error {
	log := pkglog.GetLoggerFromContext(ctx)

	ok, err := uc.teamRepo.CheckUserAndAssigneeAreTeammates(ctx, t.CreatedBy, t.AssigneeID, t.TeamID)
	if err != nil {
		log.Error("An error occurred while creating the team",
			logging.ErrAttr(err))
		return errors.New("something went wrong while checking permissions")
	} else if !ok {
		return errors.New("you or assignee aren't a member")
	}

	id, err := uc.taskRepo.CreateTask(ctx, t)
	if err != nil {
		log.Error("An error occurred while creating the task",
			logging.ErrAttr(err))
		return errors.New("something went wrong while creating the task")
	}

	task, err := uc.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		log.Error("An error occurred during getting the task",
			logging.Int32Attr("taskID", id),
			logging.ErrAttr(err))
	}

	err = uc.cache.Delete(ctx, task.AssigneeID, task.TeamID)
	if err != nil {
		log.Error("An error occurred during deleting the cache",
			logging.ErrAttr(err))
	}

	return nil
}

func (uc *TaskUC) GetTasks(ctx context.Context, pag domain.GetTasksPaginate) ([]*domain.TaskWithComments, error) {
	log := pkglog.GetLoggerFromContext(ctx)

	page := int32(1)
	p, ok := ctx.Value("p").(int32)
	if ok {
		page = p
	}

	var assID int32
	var teamID int32
	var status string

	if pag.AssigneeID != nil {
		assID = *pag.AssigneeID
	}
	if pag.TeamID != nil {
		teamID = *pag.TeamID
	}
	if pag.Status != nil {
		status = *pag.Status
	}
	tasksR, ok, err := uc.cache.Get(ctx, assID, teamID, page, status)
	if err != nil {
		log.Error("Something went wrong during getting the tasks from Redis",
			logging.ErrAttr(err))
		return nil, errors.New("something went wrong, try again")
	} else if ok {
		return tasksR, nil
	}

	tasksM, err := uc.taskRepo.GetTasksWithPagination(ctx, pag)
	if err != nil {
		return nil, errors.New("invalid entries")
	}

	tasks := make([]*domain.TaskWithComments, 0, len(tasksM))

	for _, item := range tasksM {
		comms, err := uc.taskRepo.GetComments(ctx, item.ID)
		if err != nil {
			log.Error("Failed to receive the comments",
				logging.ErrAttr(err),
				logging.Int32Attr("taskID", item.ID))
		}

		task := &domain.TaskWithComments{
			Task:     *item,
			Comments: comms,
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (uc *TaskUC) UpdateTask(ctx context.Context, t domain.TaskPatch, taskID, userID int32) error {
	log := pkglog.GetLoggerFromContext(ctx)

	ok, err := uc.taskRepo.IsAssigneeOrCreator(ctx, userID, taskID)
	if err != nil {
		log.Error("Something went wrong during checking the permissions",
			logging.ErrAttr(err))
		return errors.New("something went wrong, try again")
	} else if !ok {
		return errors.New("you aren't an assignee or a creator of the task")
	}

	err = uc.taskRepo.UpdateTask(ctx, t, taskID, userID)
	if err != nil {
		log.Error("Something went wrong during updating the task",
			logging.ErrAttr(err))
		return errors.New("something went wrong, try again")
	}

	task, err := uc.taskRepo.GetTaskByID(ctx, taskID)
	if err != nil {
		log.Error("An error occurred during getting the task",
			logging.Int32Attr("taskID", taskID),
			logging.ErrAttr(err))
	}

	err = uc.cache.Delete(ctx, task.AssigneeID, task.TeamID)
	if err != nil {
		log.Error("Something went wrong during deleting the tasks from Redis",
			logging.ErrAttr(err))
	}

	return nil
}

func (uc *TaskUC) CreateComment(ctx context.Context, comm domain.Comment) error {
	log := pkglog.GetLoggerFromContext(ctx)

	ok, err := uc.taskRepo.IsAssigneeOrCreator(ctx, comm.UserID, comm.TaskID)
	if err != nil {
		log.Error("Something went wrong during checking the permissions",
			logging.ErrAttr(err))
		return errors.New("something went wrong, try again")
	} else if !ok {
		return errors.New("you aren't an assignee or a creator of the task in order to create the comment")
	}

	err = uc.taskRepo.CreateComment(ctx, comm)
	if err != nil {
		log.Error("Something went wrong during creating the comment",
			logging.ErrAttr(err))
		return errors.New("something went wrong, try again")
	}

	task, err := uc.taskRepo.GetTaskByID(ctx, comm.TaskID)
	if err != nil {
		log.Error("Something went wrong during getting the task",
			logging.ErrAttr(err))
		return nil
	}

	err = uc.cache.DeleteByTeamID(ctx, task.TeamID)
	if err != nil {
		log.Error("Something went wrong during deleting the tasks from Redis",
			logging.ErrAttr(err))
	}

	return nil
}

func (uc *TaskUC) GetHistory(ctx context.Context, taskID int32) ([]*domain.TaskEvent, error) {
	history, err := uc.taskRepo.GetEvents(ctx, taskID)
	if err != nil {
		return nil, errors.New("invalid entries")
	}

	return history, nil
}
