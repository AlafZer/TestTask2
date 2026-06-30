package http

import (
	"strings"
	"time"
)

type Response[T any] struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"email,required"`
	Password string `json:"password" validate:"min=6,max=128,required"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"email,required"`
	Password string `json:"password" validate:"min=6,max=128,required"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"max=32,required"`
}

type CreateTeamRequest struct {
	Name string `json:"name" validate:"min=1,max=64,required"`
}

type TeamResponse struct {
	ID        int32     `json:"id,omitempty"`
	Name      string    `json:"name,omitempty"`
	CreatedBy int32     `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type InviteUserRequest struct {
	UserID int32 `json:"user_id" validate:"required"`
}

type CreateTaskRequest struct {
	Name       string `json:"name" validate:"min=1,max=64,required"`
	Descr      string `json:"descr" validate:"required"`
	CreatedBy  int32  `json:"created_by" validate:"required"`
	TeamID     int32  `json:"team_id" validate:"required"`
	AssigneeID int32  `json:"assignee_id" validate:"required"`
	Status     string `json:"status" validate:"required"`
}

type TaskResponse struct {
	ID         int32      `json:"id"`
	Name       string     `json:"name"`
	Descr      string     `json:"descr"`
	CreatedBy  int32      `json:"created_by"`
	TeamID     int32      `json:"team_id"`
	AssigneeID int32      `json:"assignee_id"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	Comments   []*Comment `json:"comments,omitempty"`
}

type UpdateTaskRequest struct {
	Name       *string `json:"name,omitempty" validate:"omitempty,min=1,max=64"`
	Descr      *string `json:"descr,omitempty" validate:"omitempty,max=512"`
	AssigneeID *int32  `json:"assignee_id,omitempty" validate:"omitempty,min=1"`
	TeamID     *int32  `json:"team_id,omitempty" validate:"omitempty,min=1"`
	Status     *string `json:"status,omitempty" validate:"omitempty,oneof=TODO DONE CANCELLED IN_PROGRESS"`
}

func (r *UpdateTaskRequest) Normalize() {
	r.Name = normalizeStringPtr(r.Name)
	r.Descr = normalizeStringPtr(r.Descr)
	r.Status = normalizeStringPtr(r.Status)
}

func normalizeStringPtr(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

type Comment struct {
	ID        int32     `json:"id,omitempty"`
	TaskID    int32     `json:"task_id,omitempty"`
	UserID    int32     `json:"user_id" validate:"required"`
	Comment   string    `json:"comment" validate:"min=1,max=4096,required"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type TaskEvent struct {
	ID         int32     `json:"id,omitempty"`
	Type       string    `json:"type,omitempty"`
	TaskID     int32     `json:"task_id,omitempty"`
	UpdatedBy  int32     `json:"updated_by,omitempty"`
	CreatedBy  int32     `json:"created_by,omitempty"`
	AssigneeID int32     `json:"assignee_id,omitempty"`
	TeamID     int32     `json:"team_id,omitempty"`
	Name       string    `json:"name,omitempty"`
	Descr      string    `json:"descr,omitempty"`
	Status     string    `json:"status,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
