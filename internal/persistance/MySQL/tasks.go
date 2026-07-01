package MySQLPersistance

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"TestTask2/internal/persistance/MySQL/sqlc"
	"context"
	"database/sql"
	"errors"
)

func toNullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}

	return sql.NullString{
		String: *value,
		Valid:  true,
	}
}

func toNullInt32(value *int32) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}

	return sql.NullInt32{
		Int32: *value,
		Valid: true,
	}
}

type TaskRepo struct {
	q *sqlc.Queries
	l int32
}

func NewTaskRepo(q *sqlc.Queries) *TaskRepo {
	return &TaskRepo{q: q, l: config.CfgHolder.Get().MySQL.Limit}
}

var (
	ErrTaskNotFound     = errors.New("the task doesn't exist")
	ErrTasksNotFound    = errors.New("there aren't tasks to display")
	ErrCommentsNotFound = errors.New("the comments doesn't exist")
	ErrEventsNotFound   = errors.New("the events weren't found")
)

func (tar *TaskRepo) CreateTask(ctx context.Context, tkc domain.TaskToCreate) (domain.Task, error) {

	tk, err := tar.q.CreateTask(ctx, sqlc.CreateTaskParams{
		Name:       tkc.Name,
		Descr:      tkc.Descr,
		AssigneeID: tkc.AssigneeID,
		TeamID:     tkc.TeamID,
		CreatedBy:  tkc.CreatedBy,
	})
	if err != nil {
		return domain.Task{}, err
	}

	return domain.Task{
		ID:         tk.ID,
		Name:       tk.Name,
		Descr:      tk.Descr,
		CreatedBy:  tk.CreatedBy,
		TeamID:     tk.TeamID,
		AssigneeID: tk.AssigneeID,
		CreatedAt:  tk.CreatedAt.Time,
		UpdatedAt:  tk.UpdatedAt.Time,
		Status:     tk.Status,
	}, nil
}

func (tar *TaskRepo) UpdateTask(ctx context.Context, ta domain.TaskPatch, taskID, userID int32) (domain.Task, error) {
	task, err := tar.q.UpdateTask(ctx, sqlc.UpdateTaskParams{
		Name:   toNullString(ta.Name),
		Descr:  toNullString(ta.Descr),
		Status: toNullString(ta.Status),
		TaskID: taskID,
		UserID: userID,
	})
	if err != nil {
		return domain.Task{}, err
	}

	return domain.Task{
		ID:         task.ID,
		Name:       task.Name,
		Descr:      task.Descr,
		CreatedBy:  task.CreatedBy,
		TeamID:     task.TeamID,
		AssigneeID: task.AssigneeID,
		CreatedAt:  task.CreatedAt.Time,
		UpdatedAt:  task.UpdatedAt.Time,
		Status:     task.Status,
	}, nil
}

func (tar *TaskRepo) GetTasksWithPagination(ctx context.Context, pag domain.GetTasksPaginate) ([]*domain.Task, error) {
	page := ctx.Value("p").(int32)
	arr, err := tar.q.GetTasks(ctx, sqlc.GetTasksParams{
		Limit:      tar.l,
		Offset:     tar.l * (page - 1),
		TeamID:     toNullInt32(pag.TeamID),
		Status:     toNullString(pag.Status),
		AssigneeID: toNullInt32(pag.AssigneeID),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTasksNotFound
	} else if err != nil {
		return nil, err
	}

	tasks := make([]*domain.Task, 0, len(arr))

	for _, item := range arr {
		task := &domain.Task{
			ID:         item.ID,
			Name:       item.Name,
			Descr:      item.Descr,
			CreatedBy:  item.CreatedBy,
			TeamID:     item.TeamID,
			AssigneeID: item.AssigneeID,
			CreatedAt:  item.CreatedAt.Time,
			UpdatedAt:  item.UpdatedAt.Time,
			Status:     item.Status,
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (tar *TaskRepo) CreateComment(ctx context.Context, c domain.Comment) (domain.Comment, error) {
	comm, err := tar.q.CreateComment(ctx, sqlc.CreateCommentParams{
		TaskID:  c.TaskID,
		UserID:  c.UserID,
		Comment: c.Comment,
	})
	if err != nil {
		return domain.Comment{}, err
	}

	return domain.Comment{
		ID:        comm.ID,
		TaskID:    comm.TaskID,
		UserID:    comm.UserID,
		Comment:   comm.Comment,
		CreatedAt: comm.CreatedAt.Time,
	}, nil
}

func (tar *TaskRepo) GetComments(ctx context.Context, taskID int32) ([]*domain.Comment, error) {
	arr, err := tar.q.GetCommentsByID(ctx, sqlc.GetCommentsByIDParams{
		TaskID: taskID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCommentsNotFound
	} else if err != nil {
		return nil, err
	}

	comments := make([]*domain.Comment, 0, len(arr))

	for _, item := range arr {
		comment := &domain.Comment{
			ID:        item.ID,
			TaskID:    item.TaskID,
			UserID:    item.UserID,
			Comment:   item.Comment,
			CreatedAt: item.CreatedAt.Time,
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

func (tar *TaskRepo) CreateEvent(ctx context.Context, task domain.Task, typ string, userID int32) error {
	return tar.q.CreateEvent(ctx, sqlc.CreateEventParams{
		Name: sql.NullString{
			String: task.Name,
			Valid:  task.Name != "",
		},
		Descr: sql.NullString{
			String: task.Descr,
			Valid:  task.Descr != "",
		},
		AssigneeID: sql.NullInt32{
			Int32: task.AssigneeID,
			Valid: task.AssigneeID != 0,
		},
		TeamID: sql.NullInt32{
			Int32: task.TeamID,
			Valid: task.TeamID != 0,
		},
		UpdatedBy: userID,
		Status: sql.NullString{
			String: task.Status,
			Valid:  task.Status != "",
		},
		Type:      typ,
		CreatedBy: task.CreatedBy,
	})
}

func (tar *TaskRepo) GetEvents(ctx context.Context, taskID int32) ([]*domain.TaskEvent, error) {
	page := ctx.Value("p").(int32)
	arr, err := tar.q.GetTaskHistoryByID(ctx, sqlc.GetTaskHistoryByIDParams{
		TaskID: taskID,
		Limit:  tar.l,
		Offset: tar.l * (page - 1),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrEventsNotFound
	} else if err != nil {
		return nil, err
	}

	events := make([]*domain.TaskEvent, 0, len(arr))

	for _, item := range arr {
		event := &domain.TaskEvent{
			ID:         item.ID,
			Type:       item.Type,
			TaskID:     item.TaskID,
			UpdatedBy:  item.UpdatedBy,
			CreatedBy:  item.CreatedBy,
			AssigneeID: item.AssigneeID.Int32,
			TeamID:     item.TeamID.Int32,
			Name:       item.Name.String,
			Descr:      item.Descr.String,
			Status:     item.Status.String,
			CreatedAt:  item.CreatedAt.Time,
		}

		events = append(events, event)
	}

	return events, err
}

func (tar *TaskRepo) IsAssigneeOrCreator(ctx context.Context, userID, taskID int32) (bool, error) {
	return tar.q.IsAssigneeOrCreator(ctx, sqlc.IsAssigneeOrCreatorParams{
		ID:     taskID,
		UserID: userID,
	})
}

func (tar *TaskRepo) GetTaskByID(ctx context.Context, id int32) (domain.Task, error) {
	task, err := tar.q.GetTaskByID(ctx, sqlc.GetTaskByIDParams{
		ID: id,
	})
	if err != nil {
		return domain.Task{}, err
	}

	return domain.Task{
		ID:         task.ID,
		Name:       task.Name,
		Descr:      task.Descr,
		CreatedBy:  task.CreatedBy,
		TeamID:     task.TeamID,
		AssigneeID: task.AssigneeID,
		CreatedAt:  task.CreatedAt.Time,
		UpdatedAt:  task.UpdatedAt.Time,
		Status:     task.Status,
	}, nil
}
