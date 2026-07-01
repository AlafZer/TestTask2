package http

import (
	"TestTask2/internal/domain"
	"TestTask2/pkg/pkglog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/theartofdevel/logging"
)

func (srv *Server) register(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req RegisterRequest
	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	err = srv.userUC.RegisterUser(r.Context(), domain.UserToCreate{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
	})
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while storing the user")
		return
	}

	resp := Response[struct{}]{
		Error:   false,
		Message: "You successfully signed up",
	}

	err = srv.writeJSON(w, http.StatusCreated, resp)
	log.Error("Failed to send the message to the user", logging.ErrAttr(err))
}

func (srv *Server) login(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req LoginRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	tokens, err := srv.userUC.LoginUser(r.Context(), domain.UnauthorizedUser{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred during logging the user")
		return
	}

	resp := Response[LoginResponse]{
		Error:   false,
		Message: "You successfully signed in",
		Data: LoginResponse{
			AccessToken:  tokens.AccessToken,
			RefreshToken: tokens.RefreshToken,
		},
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to the user", logging.ErrAttr(err))
	}
}

func (srv *Server) refresh(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req RefreshRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	tkns, err := srv.userUC.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during refreshing the refresh token")
		return
	}

	resp := Response[LoginResponse]{
		Error:   false,
		Message: "you've successfully refreshed your tokens",
		Data: LoginResponse{
			AccessToken:  tkns.AccessToken,
			RefreshToken: tkns.RefreshToken,
		},
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to the user", logging.ErrAttr(err))
	}
}

func (srv *Server) createTeam(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req CreateTeamRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	team, err := srv.teamUC.CreateTeam(r.Context(), domain.Team{
		Name:      req.Name,
		CreatedBy: r.Context().Value(ClaimsKey{}).(CustomClaims).UserID,
	})
	if err != nil {
		srv.sendErr(w, log, err, "something went wrong during creating the team")
		return
	}

	resp := Response[TeamResponse]{
		Error:   false,
		Message: "The team have been successfully created",
		Data: TeamResponse{
			ID:        team.ID,
			Name:      team.Name,
			CreatedBy: team.CreatedBy,
			CreatedAt: team.CreatedAt,
		},
	}

	err = srv.writeJSON(w, http.StatusCreated, resp)
	if err != nil {
		log.Error("Failed to send the message to the user", logging.ErrAttr(err))
	}
}

func (srv *Server) getTeams(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	userID := r.Context().Value(ClaimsKey{}).(CustomClaims).UserID

	teams, err := srv.teamUC.GetTeamsByUserID(r.Context(), userID)
	if err != nil {
		srv.sendErr(w, log, err, "something went wrong during extracting the teams")
		return
	}

	teamsResp := make([]*TeamResponse, 0, len(teams))

	for _, team := range teams {
		teamsResp = append(teamsResp, &TeamResponse{
			ID:        team.ID,
			Name:      team.Name,
			CreatedBy: team.CreatedBy,
			CreatedAt: team.CreatedAt,
		})
	}

	resp := Response[[]*TeamResponse]{
		Error:   false,
		Message: "The teams were successfully extracted",
		Data:    teamsResp,
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to the user", logging.ErrAttr(err))
	}
}

func (srv *Server) inviteUser(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req InviteUserRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	teamID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || teamID < 1 {
		srv.sendErr(w, log, err, "Invalid TeamID")
		return
	}

	adminID := r.Context().Value(ClaimsKey{}).(CustomClaims).UserID

	err = srv.teamUC.InviteUser(r.Context(), req.UserID, int32(teamID), adminID)

	resp := Response[struct{}]{
		Error:   false,
		Message: "You successfully invited the user to the team",
	}
	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to the user", logging.ErrAttr(err))
	}
}

func (srv *Server) createTask(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req CreateTaskRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	task, err := srv.taskUC.CreateTask(r.Context(), domain.TaskToCreate{
		Name:       req.Name,
		Descr:      req.Descr,
		CreatedBy:  req.CreatedBy,
		TeamID:     req.TeamID,
		AssigneeID: req.AssigneeID,
		Status:     req.Status,
	})
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during creating the task")
		return
	}

	resp := Response[TaskResponse]{
		Error:   false,
		Message: "The task was successfully created",
		Data: TaskResponse{
			ID:         task.ID,
			Name:       task.Name,
			Descr:      task.Descr,
			CreatedBy:  task.CreatedBy,
			TeamID:     task.TeamID,
			AssigneeID: task.AssigneeID,
			Status:     task.Status,
			CreatedAt:  task.CreatedAt,
			UpdatedAt:  task.UpdatedAt,
			Comments:   nil,
		},
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to user", logging.ErrAttr(err))
	}
}

func (srv *Server) updateTask(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req UpdateTaskRequest

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	req.Normalize()

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	taskID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || taskID < 1 {
		srv.sendErr(w, log, err, "Invalid TaskID")
		return
	}

	userID := r.Context().Value(ClaimsKey{}).(CustomClaims).UserID

	task, err := srv.taskUC.UpdateTask(r.Context(), domain.TaskPatch{
		Name:   req.Name,
		Descr:  req.Descr,
		Status: req.Status,
	}, int32(taskID), userID)
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during updating the task")
		return
	}

	resp := Response[TaskResponse]{
		Error:   false,
		Message: "The task was successfully updated",
		Data: TaskResponse{
			ID:         task.ID,
			Name:       task.Name,
			Descr:      task.Descr,
			CreatedBy:  task.CreatedBy,
			TeamID:     task.TeamID,
			AssigneeID: task.AssigneeID,
			Status:     task.Status,
			CreatedAt:  task.CreatedAt,
			UpdatedAt:  task.UpdatedAt,
		},
	}
	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to user", logging.ErrAttr(err))
	}
}

func (srv *Server) getTasks(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	pag := domain.GetTasksPaginate{
		AssigneeID: nil,
		TeamID:     nil,
		Status:     nil,
	}

	if tmp := r.URL.Query().Get("assignee_id"); tmp != "" {
		a, err := strconv.Atoi(tmp)
		if err != nil || a < 1 {
			srv.sendErr(w, log, err, "Wrong assignee_id")
			return
		}
		assigneeID := int32(a)
		pag.AssigneeID = &assigneeID
	}
	if tmp := r.URL.Query().Get("team_id"); tmp != "" {
		t, err := strconv.Atoi(tmp)
		if err != nil || t < 1 {
			srv.sendErr(w, log, err, "Wrong team_id")
			return
		}
		teamID := int32(t)
		pag.TeamID = &teamID
	}
	if tmp := r.URL.Query().Get("status"); tmp != "" {
		pag.Status = &tmp
	}

	dTasks, err := srv.taskUC.GetTasks(r.Context(), pag)
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during retrieving the tasks")
		return
	}

	tasks := make([]*TaskResponse, 0, len(dTasks))

	for _, item := range dTasks {
		comments := make([]*Comment, 0, len(item.Comments))

		for _, com := range item.Comments {
			comment := &Comment{
				ID:        com.ID,
				TaskID:    com.TaskID,
				UserID:    com.UserID,
				Comment:   com.Comment,
				CreatedAt: com.CreatedAt,
			}

			comments = append(comments, comment)
		}

		task := &TaskResponse{
			ID:         item.ID,
			Name:       item.Name,
			Descr:      item.Descr,
			CreatedBy:  item.CreatedBy,
			TeamID:     item.TeamID,
			AssigneeID: item.AssigneeID,
			Status:     item.Status,
			CreatedAt:  item.CreatedAt,
			UpdatedAt:  item.UpdatedAt,
			Comments:   comments,
		}

		tasks = append(tasks, task)
	}

	resp := Response[[]*TaskResponse]{
		Error:   false,
		Message: "The tasks",
		Data:    tasks,
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to user", logging.ErrAttr(err))
	}
}

func (srv *Server) createComment(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	var req Comment

	err := srv.readJSON(w, r, &req)
	if err != nil {
		srv.sendErr(w, log, err, "An error occurred while parsing JSON")
		return
	}

	err = srv.validate(req)
	if err != nil {
		srv.sendErr(w, log, err, "Validation error was captured")
		return
	}

	tmp, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || tmp < 1 {
		srv.sendErr(w, log, err, "Wrong task_id")
	}

	taskID := int32(tmp)

	comm, err := srv.taskUC.CreateComment(r.Context(), domain.Comment{
		TaskID:  taskID,
		UserID:  req.UserID,
		Comment: req.Comment,
	})
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during creating the comment")
	}

	resp := Response[Comment]{
		Error:   false,
		Message: "The comment was successfully created",
		Data: Comment{
			ID:        comm.ID,
			TaskID:    comm.TaskID,
			UserID:    comm.UserID,
			Comment:   comm.Comment,
			CreatedAt: comm.CreatedAt,
		},
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to user", logging.ErrAttr(err))
	}
}

func (srv *Server) getHistory(w http.ResponseWriter, r *http.Request) {
	log := pkglog.GetLoggerFromContext(r.Context())

	tmp, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || tmp < 1 {
		srv.sendErr(w, log, err, "Wrong task_id")
	}

	taskID := int32(tmp)

	arr, err := srv.taskUC.GetHistory(r.Context(), taskID)
	if err != nil {
		srv.sendErr(w, log, err, "Something went wrong during getting the history")
	}

	history := make([]*TaskEvent, 0, len(arr))

	for _, item := range arr {
		event := &TaskEvent{
			ID:         item.ID,
			Type:       item.Type,
			TaskID:     item.TaskID,
			UpdatedBy:  item.UpdatedBy,
			CreatedBy:  item.CreatedBy,
			AssigneeID: item.AssigneeID,
			TeamID:     item.TeamID,
			Name:       item.Name,
			Descr:      item.Descr,
			Status:     item.Status,
			CreatedAt:  item.CreatedAt,
		}

		history = append(history, event)
	}

	resp := Response[[]*TaskEvent]{
		Error:   false,
		Message: "History of the task",
		Data:    history,
	}

	err = srv.writeJSON(w, http.StatusOK, resp)
	if err != nil {
		log.Error("Failed to send the message to user", logging.ErrAttr(err))
	}
}
