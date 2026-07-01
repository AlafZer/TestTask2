package usecase

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"TestTask2/pkg/pkglog"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/theartofdevel/logging"
	"golang.org/x/crypto/bcrypt"
)

type CustomClaims struct {
	jwt.RegisteredClaims
	UserID int32  `json:"user_id"`
	Email  string `json:"email"`
}

const (
	dummyPassword = ".OOs;zW5Fvvd_=ip>Mox%dRB)UjCcKcLJ]^L#|VY@SAng<74-~'MzvZYc1v*Go7X"
)

type UserRepository interface {
	CreateUser(
		ctx context.Context,
		u domain.UserToCreate,
	) error

	GetUser(
		ctx context.Context,
		email string,
	) (domain.User, error)
}

type RefreshRepository interface {
	Set(
		ctx context.Context,
		hash string,
		email string,
		userID int32,
	) error

	Consume(ctx context.Context,
		hash string,
	) (domain.RefreshInfo, bool, error)
}

type UserUC struct {
	userRepo    UserRepository
	refreshRepo RefreshRepository
}

func NewUserUC(userRepo UserRepository, refreshRepo RefreshRepository) *UserUC {
	return &UserUC{userRepo: userRepo, refreshRepo: refreshRepo}
}

func (uc *UserUC) RegisterUser(ctx context.Context, usr domain.UserToCreate) error {
	log := pkglog.GetLoggerFromContext(ctx)

	pwd, err := bcrypt.GenerateFromPassword([]byte(usr.Password), 10)
	if err != nil {
		return errors.New("failed to register, try again")
	}
	usr.Password = string(pwd)

	err = uc.userRepo.CreateUser(ctx, usr)
	if err != nil {
		log.Error("An error occurred while register the user",
			logging.ErrAttr(err))
		return errors.New("the user already exists")
	}

	return nil
}

func (uc *UserUC) LoginUser(ctx context.Context, usr domain.UnauthorizedUser) (domain.JWTTokens, error) {
	log := pkglog.GetLoggerFromContext(ctx)

	var tkns domain.JWTTokens

	user, err := uc.userRepo.GetUser(ctx, usr.Email)
	if err != nil {
		log.Error("An error occurred while getting the user from storage",
			logging.ErrAttr(err))
		return tkns, errors.New("user doesn't exist")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(usr.Password))
	if err != nil {
		log.Error("An error occurred while comparing the password and the hash",
			logging.ErrAttr(err))
		_ = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(dummyPassword))
		return tkns, errors.New("invalid email or password")
	}

	refreshToken, err := uc.generateRefreshToken()
	if err != nil {
		log.Error("Something went wrong during generating the refresh_token",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during generating the refresh_token")
	}
	tkns.RefreshToken = refreshToken

	accessToken, err := uc.generateAccessToken(user.ID, user.Email)
	if err != nil {
		log.Error("Something went wrong during generating the access_token",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during generating the access_token")
	}
	tkns.AccessToken = accessToken

	hash := uc.hashRefreshToken(refreshToken)

	err = uc.refreshRepo.Set(ctx, hash, user.Email, user.ID)
	if err != nil {
		log.Error("Something went wrong during storing the refresh_token into Redis",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during storing the refresh_token")
	}

	return tkns, nil
}

func (uc *UserUC) Refresh(ctx context.Context, rt string) (domain.JWTTokens, error) {
	var tkns domain.JWTTokens

	log := pkglog.GetLoggerFromContext(ctx)

	hash1 := uc.hashRefreshToken(rt)
	usrInfo, ok, err := uc.refreshRepo.Consume(ctx, hash1)
	if err != nil {
		log.Error("Something went wrong during consuming a refresh_token from Redis",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong, try again")
	} else if !ok {
		return tkns, errors.New("refresh_token doesn't exist or it's expired")
	}

	refreshToken, err := uc.generateRefreshToken()
	if err != nil {
		log.Error("Something went wrong during generating the refresh_token",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during generating the refresh_token")
	}
	tkns.RefreshToken = refreshToken

	accessToken, err := uc.generateAccessToken(usrInfo.UserID, usrInfo.Email)
	if err != nil {
		log.Error("Something went wrong during generating the access_token",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during generating the access_token")
	}
	tkns.AccessToken = accessToken

	hash2 := uc.hashRefreshToken(refreshToken)

	err = uc.refreshRepo.Set(ctx, hash2, usrInfo.Email, usrInfo.UserID)
	if err != nil {
		log.Error("Something went wrong during storing the refresh_token into Redis",
			logging.ErrAttr(err))
		return tkns, errors.New("something went wrong during storing the refresh_token")
	}

	return tkns, nil
}

func (uc *UserUC) generateAccessToken(userID int32, email string) (string, error) {
	now := time.Now()

	claims := CustomClaims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(config.CfgHolder.Get().JWT.AccessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret := []byte(config.CfgHolder.Get().JWT.Secret)

	return token.SignedString(secret)
}

func (uc *UserUC) generateRefreshToken() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (uc *UserUC) hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
