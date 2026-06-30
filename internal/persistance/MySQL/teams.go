package MySQLPersistance

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"TestTask2/internal/persistance/MySQL/sqlc"
	"TestTask2/internal/transport/http"
	"context"
	"database/sql"
	"errors"
)

type TeamRepo struct {
	q *sqlc.Queries
	l int32
}

func NewTeamRepo(q *sqlc.Queries) *TeamRepo {
	return &TeamRepo{q: q, l: config.CfgHolder.Get().MySQL.Limit}
}

var (
	ErrTeamsNotFound = errors.New("the user isn't subscribed on any team")
)

func (tmr *TeamRepo) CreateTeam(ctx context.Context, name string, user domain.User) (domain.Team, error) {
	team, err := tmr.q.CreateTeam(ctx, sqlc.CreateTeamParams{
		Name:      name,
		CreatedBy: user.ID,
	})
	if err != nil {
		return domain.Team{}, err
	}

	return domain.Team{
		ID:        team.ID,
		Name:      team.Name,
		CreatedBy: team.CreatedBy,
		CreatedAt: team.CreatedAt.Time,
	}, nil
}

func (tmr *TeamRepo) InviteTheUser(ctx context.Context, teamID, userID int32) error {
	return tmr.q.InviteTheUser(ctx, sqlc.InviteTheUserParams{
		UserID: userID,
		TeamID: teamID,
	})
}

func (tmr *TeamRepo) GetAllTeamsByUserID(ctx context.Context, id int32) ([]*domain.Team, error) {
	page := ctx.Value(http.PageKey{}).(int32)
	arr, err := tmr.q.GetAllTeamsByUserID(ctx, sqlc.GetAllTeamsByUserIDParams{
		UserID: id,
		Limit:  tmr.l,
		Offset: tmr.l * (page - 1),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTeamsNotFound
	} else if err != nil {
		return nil, err
	}

	teams := make([]*domain.Team, 0, len(arr))

	for _, item := range arr {
		team := &domain.Team{
			ID:        item.TeamID,
			Name:      item.Name.String,
			CreatedBy: item.CreatedBy.Int32,
			CreatedAt: item.CreatedAt.Time,
		}

		teams = append(teams, team)
	}

	return teams, nil
}
