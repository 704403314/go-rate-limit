package config

import "time"

const (
	LimitFixWindowMax     = 500              // 固定窗口   最大请求数
	FixWindowSecond       = 10 * time.Second // 固定窗口  窗口时间范围
	LimitSlidingWindowMax = 50               // 滑动窗口  最大请求数
	SlidingWindow         = 5 * time.Second  // 滑动窗口 窗口时间范围
	LeakyBucketCapacity   = 500              // 漏桶 容量
	LimitLeakyBucketRate  = 100              // 漏桶 漏水速率，即100个每秒
	LimitTokenBucketRate  = 100              // 令牌桶 生成令牌速度，即100个每秒
	TokenBucketCapacity   = 500              // 令牌桶 容量
)
