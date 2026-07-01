package MySQLPersistance

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"TestTask2/internal/persistance/MySQL/sqlc"
	"context"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
)

type UserRepo struct {
	q *sqlc.Queries
	l int32
}

const mysqlDuplicateEntryCode uint16 = 1062

func NewUsersRepo(q *sqlc.Queries) *UserRepo {
	return &UserRepo{q: q, l: config.CfgHolder.Get().MySQL.Limit}
}

var (
	ErrUserAlreadyExists = errors.New("the user already exists")
	ErrUserNotFound      = errors.New("failed to find the user by email")
)

func (up *UserRepo) CreateUser(ctx context.Context, u domain.UserToCreate) error {
	err := up.q.CreateUser(ctx, sqlc.CreateUserParams{
		Email:    u.Email,
		Password: u.Password,
		Name:     u.Name,
	})
	var myError *mysql.MySQLError

	if errors.As(err, &myError) {
		if myError.Number == mysqlDuplicateEntryCode {
			return ErrUserAlreadyExists
		}
		return err
	} else if err != nil {
		return err
	}

	return nil
}

func (up *UserRepo) GetUser(ctx context.Context, email string) (domain.User, error) {
	user, err := up.q.GetByEmail(ctx, sqlc.GetByEmailParams{
		Email: email,
	})

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, ErrUserNotFound
	}

	return domain.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Password:  user.Password,
		CreatedAt: user.CreatedAt.Time,
	}, nil
}
