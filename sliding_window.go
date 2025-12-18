package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go-rate-limit/config"
	redisDb "go-rate-limit/db"
	"net/http"
	"time"
)

func main() {
	r := gin.Default()
	apiPath := "/user/login"
	r.GET(apiPath, slidingRateLimitMiddleware(apiPath), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"msg": "user info"})
	})

	r.Run(":8080")
}

func slidingRateLimitMiddleware(apiPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		key := fmt.Sprintf("sliding_limit:%s:ip:%s", apiPath, ip)

		if !checkSlidingLimit(key, config.SlidingWindow, config.LimitSlidingWindowMax, time.Now().UnixMilli()) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func checkSlidingLimit(key string, window time.Duration, maxCount int64, currentTimestamp int64) bool {
	// 使用 Lua 脚本保证原子性（推荐）
	script := `
-- KEYS[1] = 限流 key
-- ARGV[1] = 窗口大小（秒）
-- ARGV[2] = 最大请求数
-- ARGV[3] = 当前时间戳（毫秒）

local window = tonumber(ARGV[1])
local limit = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local windowStart = now - window * 1000

-- 清理过期请求
redis.call('ZREMRANGEBYSCORE', KEYS[1], 0, windowStart)

-- 获取当前窗口内请求数
local count = redis.call('ZCARD', KEYS[1])

if count >= limit then
    return 0  -- 拒绝
else
    -- 添加新请求（member 可用唯一 ID，这里简化用时间戳 + 微秒 + 随机后缀）, score用当前时间戳
	local t = redis.call('TIME')
	math.randomseed(t[1] + t[2])	
	local unique_id = now * 1000000 + t[2] .. '-' .. tostring(math.random(1, 1000000))
    redis.call('ZADD', KEYS[1], now, unique_id)
    -- 设置随机的过期时间，避免长期占用内存
    redis.call('EXPIRE', KEYS[1], window + 100 + math.random(1, 100))
    return 1  -- 允许
end
`
	result, err := redisDb.ExecManyArgs(script, []string{key}, int(window.Seconds()), maxCount, currentTimestamp)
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
