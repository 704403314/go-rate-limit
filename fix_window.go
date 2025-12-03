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
	apiPath := "/user/info"
	r.GET(apiPath, rateLimitMiddleware(apiPath), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"msg": "user info"})
	})

	r.Run(":8080")
}

func rateLimitMiddleware(apiPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		// Rule 2: 10秒最多5次
		key10s := fmt.Sprintf("rate_limit:%s:ip:%s", apiPath, ip)

		if !checkLimit(key10s, config.LimitFixWindowMax, config.FixWindowSecond) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// checkLimit 原子化检查并增加计数
func checkLimit(key string, maxCount int64, window time.Duration) bool {
	// 使用 Lua 脚本保证原子性（推荐）
	script := `
local current = redis.call("GET", KEYS[1])
if current then
    if tonumber(current) >= tonumber(ARGV[1]) then
        return 0
    else
        return redis.call("INCR", KEYS[1])
    end
else
    -- 只有第一次才设置值和过期时间
    redis.call("SET", KEYS[1], 1, "EX", ARGV[2])
    return 1
end
`
	result, err := redisDb.ExecManyArgs(script, []string{key}, maxCount, int(window.Seconds()))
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
