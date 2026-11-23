package data

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

const (
	// contactCodeKeyTTL Lifetime of a verification code session.
	contactCodeKeyTTL = 10 * time.Minute

	// contactCodeKeyFormat Verification code session key. sha256 the target (phone/email)
	// to avoid storing the plaintext contact in the Redis key.
	contactCodeKeyFormat = ProjectPrefix + "cc:%s"
)

// ContactCodeCache Stores contact verification code sessions.
type ContactCodeCache struct {
	log *log.Helper
	rdb *redis.Client
}

func NewContactCodeCache(ctx *bootstrap.Context, rdb *redis.Client) *ContactCodeCache {
	return &ContactCodeCache{
		rdb: rdb,
		log: ctx.NewLoggerHelper("contact-code/cache/core-service"),
	}
}

func (c *ContactCodeCache) makeKey(dest string) string {
	sum := sha256.Sum256([]byte(dest))
	return fmt.Sprintf(contactCodeKeyFormat, hex.EncodeToString(sum[:]))
}

// Store Write a verification code session with a fixed TTL of contactCodeKeyTTL.
func (c *ContactCodeCache) Store(ctx context.Context, dest, code string) error {
	return c.rdb.Set(ctx, c.makeKey(dest), code, contactCodeKeyTTL).Err()
}

// Verify Check the verification code. Delete on a match (single use); return false on mismatch or absence.
func (c *ContactCodeCache) Verify(ctx context.Context, dest, code string) bool {
	key := c.makeKey(dest)
	stored, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false
		}
		c.log.Error(err)
		return false
	}
	// The session is consumed once regardless of a match.
	_ = c.rdb.Del(ctx, key).Err()
	return stored == code
}
