package rediscache

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	client *redis.Client
	ttl    time.Duration
}

const (
	name    = "tasks"
	pattern = "%s:assignee_id=%d:team_id=%d:status%s"
)

var (
	ErrKeyNotFound = errors.New("the key wasn't found")
)

func NewRedisRepo(client *redis.Client) *RedisRepo {
	return &RedisRepo{client: client, ttl: config.CfgHolder.Get().Redis.TTL}
}

func (repo *RedisRepo) Get(ctx context.Context, assigneeID, teamID, page int32, status string) ([]*domain.TaskWithComments, bool, error) {
	key := repo.getKeyByAssigneeTeamID(assigneeID, teamID, status, page)

	arr, err := repo.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}

	res := make([]*domain.TaskWithComments, 0)

	err = json.Unmarshal(arr, &res)
	if err != nil {
		return nil, false, err
	}

	return res, true, nil
}

func (repo *RedisRepo) Set(ctx context.Context, assigneeID, teamID, page int32, status string, arr []*domain.TaskWithComments) error {

	key := repo.getKeyByAssigneeTeamID(assigneeID, teamID, status, page)

	res, err := json.Marshal(arr)
	if err != nil {
		return err
	}

	return repo.client.Set(ctx, key, res, repo.ttl).Err()
}

func (repo *RedisRepo) Delete(ctx context.Context, assigneeID, teamID int32) error {
	keys, err := repo.getKeysByAssigneeTeamID(ctx, assigneeID, teamID)
	if err != nil {
		return err
	}

	var capturedErr error

	for _, key := range keys {
		err = repo.client.Del(ctx, key).Err()
		if err != nil {
			capturedErr = err
		}
	}

	return capturedErr
}

func (repo *RedisRepo) DeleteByTeamID(ctx context.Context, teamID int32) error {
	keys, err := repo.getKeysByTeamID(ctx, teamID)
	if err != nil {
		return err
	}

	var capturedErr error

	for _, key := range keys {
		err = repo.client.Del(ctx, key).Err()
		if err != nil {
			capturedErr = err
		}
	}

	return capturedErr
}

func (repo *RedisRepo) getKeysByAssigneeTeamID(ctx context.Context, assigneeID, teamID int32) ([]string, error) {
	var (
		keys   = make([]string, 0)
		format = fmt.Sprintf("*:assignee_id=%d:team_id=%d:*", assigneeID, teamID)
	)

	iter := repo.client.Scan(ctx, 0, format, 100).Iterator()

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return nil, err
	}

	return keys, nil
}

func (repo *RedisRepo) getKeysByTeamID(ctx context.Context, teamID int32) ([]string, error) {
	var (
		keys   = make([]string, 0)
		format = fmt.Sprintf("*team_id=%d*", teamID)
	)

	iter := repo.client.Scan(ctx, 0, format, 100).Iterator()

	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return nil, err
	}

	return keys, nil
}

func (repo *RedisRepo) getKeyByAssigneeTeamID(assigneeID, teamID int32, status string, page int32) string {
	return fmt.Sprintf("%s:assignee_id=%d:team_id=%d:status=%s:p=%d", name, assigneeID, teamID, status, page)
}
