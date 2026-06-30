package usecase

import (
	"TestTask2/internal/domain"
	"context"
)

type TeamRepository interface {
	CreateTeam(
		ctx context.Context,
		name string,
		user domain.User,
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
}

type TeamUC struct {
	teamRepo TeamRepository
}

func (uc *TeamUC) CreateTeam(ctx context.Context, team domain.Team) (domain.Team, error) {

}

func (uc *TeamUC) GetTeamsByUserID(ctx context.Context, userID int32) ([]*domain.Team, error) {

}

func (uc *TeamUC) InviteUser(ctx context.Context, userID, teamID int32) error {

}
