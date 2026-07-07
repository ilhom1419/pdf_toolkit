package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"document-service/internal/core/errors"
)

type TierLimit struct {
	Name          string
	MaxRateLimit  int64 // req/min
	MaxConcurrent int
	MaxQueueSize  int
}

var Tiers = map[string]TierLimit{
	"free": {
		Name:          "free",
		MaxRateLimit:  30,
		MaxConcurrent: 2,
		MaxQueueSize:  5,
	},
	"pro": {
		Name:          "pro",
		MaxRateLimit:  300,
		MaxConcurrent: 10,
		MaxQueueSize:  50,
	},
	"enterprise": {
		Name:          "enterprise",
		MaxRateLimit:  5000,
		MaxConcurrent: 50,
		MaxQueueSize:  500,
	},
}

func ApiKeyAuth(dbPool *pgxpool.Pool, redisClient *redis.Client, rapidApiSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rapidApiProxyHeader := c.Get("X-RapidAPI-Proxy-Secret")
		isRapidApiRequest := rapidApiSecret != "" && rapidApiProxyHeader != ""

		var apiKey string
		var tier TierLimit
		var hashedHex string

		if isRapidApiRequest {
			if rapidApiProxyHeader != rapidApiSecret {
				return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "Invalid RapidAPI Proxy Secret")
			}

			// Extract RapidAPI client identifier
			rapidApiUser := c.Get("X-RapidAPI-User")
			if rapidApiUser == "" {
				rapidApiUser = "rapidapi-anonymous"
			}
			rapidApiSub := c.Get("X-RapidAPI-Subscription", "free")

			// Map Subscription name to local tiers
			tierName := "free"
			subLower := strings.ToLower(rapidApiSub)
			if strings.Contains(subLower, "enterprise") || strings.Contains(subLower, "mega") || strings.Contains(subLower, "ultra") {
				tierName = "enterprise"
			} else if strings.Contains(subLower, "pro") {
				tierName = "pro"
			}

			tier = Tiers[tierName]
			apiKey = "rapidapi:" + rapidApiUser

			hasher := sha256.New()
			hasher.Write([]byte(apiKey))
			hashedHex = hex.EncodeToString(hasher.Sum(nil))
		} else {
			apiKey = c.Get("X-API-Key")
			if apiKey == "" {
				return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "X-API-Key header is required")
			}

			// Hash incoming key for verification to prevent raw key leakage
			hasher := sha256.New()
			hasher.Write([]byte(apiKey))
			hashedHex = hex.EncodeToString(hasher.Sum(nil))

			ctx := c.UserContext()

			// Query database for API key metadata - 100% database driven and dynamic
			var tierName string
			var status string
			var expiresAt time.Time
			query := "SELECT tier, status, expires_at FROM api_keys WHERE key_hash = $1"
			err := dbPool.QueryRow(ctx, query, hashedHex).Scan(&tierName, &status, &expiresAt)
			if err != nil {
				return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "Invalid API Key")
			}

			if status != "active" {
				return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "API Key is suspended or revoked")
			}

			if time.Now().After(expiresAt) {
				return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "API Key has expired")
			}

			// Update last used timestamp in the background
			go func(hash string) {
				_, _ = dbPool.Exec(context.Background(), "UPDATE api_keys SET last_used_at = NOW() WHERE key_hash = $1", hash)
			}(hashedHex)

			tier = Tiers[tierName]
		}

		c.Locals("api_key", apiKey)
		c.Locals("tier", tier)

		// Use hashed key for Redis storage to prevent raw credentials leakage in Redis memory/logs
		banKey := fmt.Sprintf("ban:%s", hashedHex)
		ctx := c.UserContext()

		// Check if temporarily banned
		banVal, err := redisClient.Get(ctx, banKey).Result()
		if err == nil && banVal != "" {
			ttl, _ := redisClient.TTL(ctx, banKey).Result()
			return errors.SendProblemDetails(c, fiber.StatusTooManyRequests, "https://api.domain.com/errors/temporary-ban", "Temporary Ban", fmt.Sprintf("Your API key is temporarily banned due to flooding. Retry after %d seconds.", int(ttl.Seconds())))
		}

		// Redis Rate Limiting using hashed key identifier
		now := time.Now()
		minuteKey := fmt.Sprintf("rate:limit:%s:%d", hashedHex, now.Unix()/60)

		pipe := redisClient.Pipeline()
		incr := pipe.Incr(ctx, minuteKey)
		pipe.Expire(ctx, minuteKey, 60*time.Second)
		_, err = pipe.Exec(ctx)
		if err != nil {
			return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Rate Limit Failed", "Rate limit check failed internally")
		}

		if incr.Val() > tier.MaxRateLimit {
			violationKey := fmt.Sprintf("violation:%s", hashedHex)
			violations, _ := redisClient.Incr(ctx, violationKey).Result()
			redisClient.Expire(ctx, violationKey, 5*time.Minute)

			var banDuration time.Duration
			switch {
			case violations >= 5:
				banDuration = 1 * time.Hour
			case violations >= 3:
				banDuration = 5 * time.Minute
			default:
				banDuration = 1 * time.Minute
			}

			_ = redisClient.Set(ctx, banKey, "banned", banDuration).Err()

			return errors.SendProblemDetails(c, fiber.StatusTooManyRequests, "https://api.domain.com/errors/rate-limit-exceeded", "Rate Limit Exceeded", fmt.Sprintf("Rate limit exceeded. Temporary ban applied for %v.", banDuration))
		}

		return c.Next()
	}
}

func AdminAuth(adminSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		secret := c.Get("X-Admin-Secret")
		if secret == "" || secret != adminSecret {
			return errors.SendProblemDetails(
				c,
				fiber.StatusUnauthorized,
				"https://api.domain.com/errors/unauthorized",
				"Unauthorized",
				"Invalid or missing X-Admin-Secret header",
			)
		}
		return c.Next()
	}
}
