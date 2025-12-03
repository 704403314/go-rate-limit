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

	// 漏桶限流中间件先处理限流
	r.GET(apiPath, LeakeyBucketRateLimitMiddleware(apiPath), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"msg": "user info"})
	})

	r.Run(":8080")
}

func LeakeyBucketRateLimitMiddleware(apiPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := fmt.Sprintf("leakey_bucket:%s:ip:%s", apiPath, ip)

		if !checkLeakeyBucket(key, config.LeakyBucketCapacity, config.LimitLeakyBucketRate) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func checkLeakeyBucket(key string, capacity int64, leakRate int64) bool {
	script := `
-- KEYS[1] = 漏桶的key
-- ARGV[1] = 桶容量
-- ARGV[2] = 漏水速率（请求/秒）

local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local leakRate = tonumber(ARGV[2])

-- 要用服务器时间，不然后续now - lastLeakTime可能出现负数
local time = redis.call('TIME')
-- 秒数*1000 + 微秒/1000
local now = tonumber(time[1]) * 1000 + math.floor(tonumber(time[2]) / 1000)

-- 获取桶的当前状态
local bucketData = redis.call('HMGET', key, 'water', 'lastLeakTime')

local currentWater = 0
local lastLeakTime = now

-- 解析现有数据
if bucketData[1] then
    currentWater = tonumber(bucketData[1])
end
if bucketData[2] then
    lastLeakTime = tonumber(bucketData[2])
end

-- 计算经过多少时间, 不能为负数
local timePassed = math.max(0, now - lastLeakTime) 

-- 计算漏水量 = 经过的时间 * 漏水速率
-- timePassed单位是毫秒，需要除以1000
local waterToLeak = math.floor((timePassed * leakRate) / 1000)

-- 更新当前水量（不能为负数）
currentWater = math.max(0, currentWater - waterToLeak)
-- 检查是否还有空间容纳新请求
if currentWater >= capacity then
    -- 桶已满，拒绝请求
    redis.call('HSET', key, 'lastLeakTime', now)  -- 更新最后漏水时间
    return 0
else
    -- 桶未满，接受请求
    currentWater = currentWater + 1
    -- 更新桶状态
	redis.call('HSET', key, 'water', currentWater)
	redis.call('HSET', key, 'lastLeakTime', now)
    
    -- 设置过期时间（避免长期占用内存）
    local ttl = math.ceil(capacity / leakRate) * 2
    redis.call('EXPIRE', key, ttl)
    
    return 1
end
`

	result, err := redisDb.ExecManyArgs(script, []string{key}, capacity, leakRate)
	if err != nil {
		return true // 降级处理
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
