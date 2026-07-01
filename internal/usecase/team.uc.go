package usecase

import (
	"TestTask2/internal/domain"
	"TestTask2/pkg/pkglog"
	"context"
	"errors"

	"github.com/theartofdevel/logging"
)

type TeamRepository interface {
	CreateTeam(
		ctx context.Context,
		t domain.Team,
	) (domain.Team, error)

	InviteTheUser(
		ctx context.Context,
		teamID int32,
		userID int32,
	) error

	GetAllTeamsByUserID(
		ctx context.Context,
		id int32,
	) ([]*domain.Team, error)

	IsAdmin(
		ctx context.Context,
		teamID,
		userID int32,
	) (bool, error)
}

type TeamUC struct {
	teamRepo TeamRepository
}

func NewTeamUC(teamRepo TeamRepository) *TeamUC {
	return &TeamUC{teamRepo: teamRepo}
}

func (uc *TeamUC) CreateTeam(ctx context.Context, t domain.Team) (domain.Team, error) {
	log := pkglog.GetLoggerFromContext(ctx)

	team, err := uc.teamRepo.CreateTeam(ctx, t)
	if err != nil {
		log.Error("An error occurred while creating the team",
			logging.ErrAttr(err))
		return domain.Team{}, errors.New("something went wrong while creating the team")
	}

	return team, nil
}

func (uc *TeamUC) GetTeamsByUserID(ctx context.Context, userID int32) ([]*domain.Team, error) {
	log := pkglog.GetLoggerFromContext(ctx)

	teams, err := uc.teamRepo.GetAllTeamsByUserID(ctx, userID)
	if err != nil {
		log.Error("An error occurred while creating the team",
			logging.ErrAttr(err))
		return nil, errors.New("something went wrong while getting the teams")
	}

	return teams, nil
}

func (uc *TeamUC) InviteUser(ctx context.Context, userID, teamID, adminID int32) error {
	log := pkglog.GetLoggerFromContext(ctx)

	ok, err := uc.teamRepo.IsAdmin(ctx, teamID, adminID)
	if err != nil {
		log.Error("An error occurred while creating the team",
			logging.ErrAttr(err))
		return errors.New("something went wrong while checking permissions")
	} else if !ok {
		return errors.New("you aren't an admin")
	}

	err = uc.teamRepo.InviteTheUser(ctx, teamID, userID)
	if err != nil {
		return errors.New("something went wrong while inviting the user")
	}

	return nil
}
