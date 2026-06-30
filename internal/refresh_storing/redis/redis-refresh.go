package redisrefresh

import (
	"TestTask2/internal/config"
	"TestTask2/internal/domain"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RefreshRepo struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRefreshRepo(client *redis.Client) *RefreshRepo {
	return &RefreshRepo{client: client, ttl: config.CfgHolder.Get().JWT.RefreshTTL}
}

func (rr *RefreshRepo) Set(ctx context.Context, hash string, email string, userID int32) error {
	key := rr.getKeyByHash(hash)
	tmp := RefreshValue{
		UserID: userID,
		Email:  email,
	}

	res, err := json.Marshal(tmp)
	if err != nil {
		return err
	}
	return rr.client.Set(ctx, key, res, rr.ttl).Err()
}

func (rr *RefreshRepo) Consume(ctx context.Context, hash string) (domain.RefreshInfo, bool, error) {
	key := rr.getKeyByHash(hash)

	data, err := rr.client.GetDel(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return domain.RefreshInfo{}, false, nil
	} else if err != nil {
		return domain.RefreshInfo{}, false, err
	}

	var tmp RefreshValue

	err = json.NewDecoder(bytes.NewReader(data)).Decode(&tmp)
	if err != nil {
		return domain.RefreshInfo{}, false, err
	}

	return domain.RefreshInfo{
		UserID: tmp.UserID,
		Email:  tmp.Email,
	}, true, nil
}

func (rr *RefreshRepo) getKeyByHash(hash string) string {
	return fmt.Sprintf("refresh:hash=%s", hash)
}
