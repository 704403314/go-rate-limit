package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go-rate-limit/config"
	redisDb "go-rate-limit/db"
	"net/http"
)

func main() {
	r := gin.Default()
	apiPath := "/user/login"

	// 限流中间件先处理限流
	r.GET(apiPath, TokenBucketRateLimitMiddleware(apiPath), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"msg": "user info"})
	})

	r.Run(":8080")
}

func TokenBucketRateLimitMiddleware(apiPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("token_bucket:%s:ip:%s", apiPath, ip)

		if !checkTokenBucket(key, config.TokenBucketCapacity, config.LimitTokenBucketRate) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func checkTokenBucket(key string, maxCount int64, tokenBucketRate int64) bool {
	script := `
-- KEYS[1] = 桶的key
-- ARGV[1] = 桶容量
-- ARGV[2] = 令牌生成速率（token/秒）

local key = KEYS[1]
local maxTokens = tonumber(ARGV[1])
local tokensPerSec = tonumber(ARGV[2])

-- 秒数*1000 + 微秒/1000
local time = redis.call('TIME')
local current_time = tonumber(time[1]) * 1000 + math.floor(tonumber(time[2]) / 1000)
local tokens = tonumber(redis.call('HGET', key, 'tokens')) or 0
local last_update = tonumber(redis.call('HGET', key, 'last_update')) or 0

-- 初始状态 满桶
if last_update == 0 then
    tokens = maxTokens
    last_update = current_time
end
-- time_diff,不能是负数
local time_diff = math.max(0, current_time - last_update)

local added_tokens = math.min(maxTokens - tokens, math.floor((time_diff * tokensPerSec) / 1000))
local new_tokens = math.min(maxTokens, tokens + added_tokens)

redis.call('HSET', key, 'last_update', current_time)

if new_tokens > 0 then
    new_tokens = new_tokens - 1
    redis.call('HSET', key, 'tokens', new_tokens)

	local ttl = math.ceil(maxTokens / tokensPerSec) * 2
    redis.call('EXPIRE', key, ttl)
    return 1
else
	redis.call('HSET', key, 'tokens', new_tokens)
    return 0
end
`
	result, err := redisDb.ExecManyArgs(script, []string{key}, maxCount, tokenBucketRate)
	if err != nil {
		// 降级：允许通过（避免因 Redis 故障拒绝所有请求），可邮件通知相关人员
		return true
	}

	if v, ok := result.(int64); ok {
		if v == 0 {
			return false
		}
	} else {
		return true
	}

	return true
}
