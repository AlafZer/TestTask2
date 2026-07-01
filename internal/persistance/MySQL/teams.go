package MySQLPersistance

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"TestTask2/internal/persistance/MySQL/sqlc"
	"TestTask2/pkg/pkglog"
	"context"
	"database/sql"
	"errors"

	"github.com/theartofdevel/logging"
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

func (tmr *TeamRepo) CreateTeam(ctx context.Context, t domain.Team) error {
	log := pkglog.GetLoggerFromContext(ctx)
	tmp, err := tmr.q.CreateTeam(ctx, sqlc.CreateTeamParams{
		Name:      t.Name,
		CreatedBy: t.CreatedBy,
	})
	if err != nil {
		return err
	}

	tmpID, err := tmp.LastInsertId()
	if err != nil {
		log.Error("something went wrong during extracting the last inserted ID",
			logging.ErrAttr(err))
	}

	ID := int32(tmpID)

	err = tmr.InviteTheUser(ctx, ID, t.CreatedBy)
	if err != nil {
		return err
	}

	return nil
}

func (tmr *TeamRepo) InviteTheUser(ctx context.Context, teamID, userID int32) error {
	return tmr.q.InviteTheUser(ctx, sqlc.InviteTheUserParams{
		UserID: userID,
		TeamID: teamID,
	})
}

func (tmr *TeamRepo) GetAllTeamsByUserID(ctx context.Context, id int32) ([]*domain.Team, error) {
	page := int32(1)
	p, ok := ctx.Value("p").(int32)
	if ok {
		page = p
	}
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

func (tmr *TeamRepo) IsAdmin(ctx context.Context, teamID, userID int32) (bool, error) {
	ok, err := tmr.q.IsAdmin(ctx, sqlc.IsAdminParams{
		UserID: userID,
		TeamID: teamID,
	})
	if err != nil {
		return false, err
	}

	return ok, nil
}

func (tmr *TeamRepo) IsMember(ctx context.Context, teamID, userID int32) (bool, error) {
	ok, err := tmr.q.IsMember(ctx, sqlc.IsMemberParams{
		TeamID: teamID,
		UserID: userID,
	})
	if err != nil {
		return false, err
	}

	return ok, nil
}

func (tmr *TeamRepo) CheckUserAndAssigneeAreTeammates(ctx context.Context, userID1, userID2, teamID int32) (bool, error) {
	c, err := tmr.q.CheckUserAndAssigneeAreTeammates(ctx, sqlc.CheckUserAndAssigneeAreTeammatesParams{
		TeamID:  teamID,
		UserID1: userID1,
		UserID2: userID2,
	})
	if err != nil {
		return false, err
	}
	return c, nil
}
