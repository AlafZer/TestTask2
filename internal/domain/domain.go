package domain

import "time"

type User struct {
	ID        int32
	Name      string
	Email     string
	Password  string
	CreatedAt time.Time
}

type UserToCreate struct {
	Email    string
	Password string
	Name     string
}

type UnauthorizedUser struct {
	Email    string
	Password string
}

type JWTTokens struct {
	AccessToken  string
	RefreshToken string
}

type RefreshInfo struct {
	UserID int32
	Email  string
}

type Team struct {
	ID        int32
	Name      string
	CreatedBy int32
	CreatedAt time.Time
}

type Task struct {
	ID         int32
	Name       string
	Descr      string
	CreatedBy  int32
	TeamID     int32
	AssigneeID int32
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Status     string
}

type TaskPatch struct {
	Name       *string
	Descr      *string
	AssigneeID *int32
	TeamID     *int32
	Status     *string
}

func (p TaskPatch) IsEmpty() bool {
	return p.Name == nil &&
		p.Descr == nil &&
		p.AssigneeID == nil &&
		p.TeamID == nil &&
		p.Status == nil
}

type TaskWithComments struct {
	Task
	Comments []*Comment
}

type TaskToCreate struct {
	Name       string
	Descr      string
	CreatedBy  int32
	TeamID     int32
	AssigneeID int32
	Status     string
}

type TaskToUpdate struct {
	Name       string
	Descr      string
	CreatedBy  int32
	TeamID     int32
	AssigneeID int32
	Status     string
}

type GetTasksPaginate struct {
	AssigneeID *int32
	TeamID     *int32
	Status     *string
}

type Comment struct {
	ID        int32
	TaskID    int32
	UserID    int32
	Comment   string
	CreatedAt time.Time
}

type TaskEvent struct {
	ID         int32
	Type       string
	TaskID     int32
	UpdatedBy  int32
	CreatedBy  int32
	AssigneeID int32
	TeamID     int32
	Name       string
	Descr      string
	Status     string
	CreatedAt  time.Time
}
