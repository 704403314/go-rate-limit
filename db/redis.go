package db

import (
	"fmt"
	"github.com/go-redis/redis"
	"go-rate-limit/config"
	"time"
)

var rdb *redis.Client

func init() {
	rdb = redis.NewClient(&redis.Options{
		Addr:         config.REDISADDR,
		Password:     config.REDISPASSWORD,
		DB:           0,
		PoolSize:     20,
		MinIdleConns: 10,
		MaxRetries:   3,
	})
	_, err := rdb.Ping().Result()
	if err != nil {
		fmt.Printf("connect redis fail....%v\n", err)
		panic("connect redis error")
	}
	// fmt.Println("connect redis success....")
}

func Get(key string) (string, error) {
	val, err := rdb.Get(key).Result()
	if err != nil {
		fmt.Printf("Get key:%v get  err:%v", key, err)
		return "", err
	}
	return val, nil
}

func MGet(keys ...string) ([]interface{}, error) {
	slice, err := rdb.MGet(keys...).Result()
	if err != nil {
		fmt.Printf("Get key:%v get  err:%v", keys, err)
		return nil, err
	}
	return slice, nil
}

func Keys(key string) ([]string, error) {
	val, err := rdb.Keys(key).Result()
	if err != nil {
		fmt.Printf("Keys key:%v get  err:%v", key, err)
		return nil, err
	}
	fmt.Printf("val: %v\n", val)
	return val, nil
}

func Decr(key string) (int64, error) {
	val, err := rdb.Decr(key).Result()
	if err != nil {
		fmt.Printf("Decr key:%v get  err:%v", key, err)
		return 0, err
	}
	fmt.Printf("the latest val: %v\n", val)
	return val, nil
}

func Incr(key string) (int64, error) {
	val, err := rdb.Incr(key).Result()
	if err != nil {
		fmt.Printf("Incr key:%v get  err:%v", key, err)
		return 0, err
	}
	fmt.Printf("Incr the latest val: %v\n", val)
	return val, nil
}

func SetInt32(key string, val int32) error {
	err := rdb.Set(key, val, 0).Err()
	if err != nil {
		fmt.Printf("Set key:%v get  err:%v", key, err)
		return err
	}
	return nil
}

func SetString(key string, val string) error {
	err := rdb.Set(key, val, 0).Err()
	if err != nil {
		fmt.Printf("Set key:%v get  err:%v", key, err)
		return err
	}
	return nil
}

func Pop(key string) (string, error) {
	val, err := rdb.RPop(key).Result()
	if err != nil {
		fmt.Printf("Pop key:%v get  err:%v", key, err)
		return "", err
	}
	fmt.Printf("the pop list val: %v\n", val)
	return val, nil
}

func LPush(key string, val string) error {
	listLen, err := rdb.LPush(key, val).Result()

	if err != nil {
		fmt.Printf("LPush key:%v get  err:%v", key, err)
		return err
	}
	fmt.Printf("the pop list len: %v\n", listLen)
	return nil
}

func LLen(key string) (int64, error) {
	val, err := rdb.LLen(key).Result()
	if err != nil {
		fmt.Printf("LLen key:%v get  err:%v", key, err)
		return 0, err
	}
	fmt.Printf("LLen val: %v\n", val)
	return val, nil
}

func SetNX(key string, val string, expire time.Duration) (bool, error) {
	setRes, err := rdb.SetNX(key, val, expire).Result()
	if err != nil {
		fmt.Printf("SetNX key:%v get  err:%v", key, err)
		return setRes, err
	}
	return setRes, nil
}

func Del(key string) error {
	err := rdb.Del(key).Err()
	if err != nil {
		fmt.Printf("Del key:%v get  err:%v", key, err)
		return err
	}
	return nil
}

func Exec(script string, key []string, arg []string) error {
	_, err := rdb.Eval(script, key, arg).Result()
	if err != nil {
		fmt.Printf("exec key:%v get  err:%v", key, err)
		return err
	}
	return nil
}

func ExecManyArgs(script string, key []string, args ...interface{}) (interface{}, error) {
	result, err := rdb.Eval(script, key, args...).Result()
	if err != nil {
		fmt.Printf("exec key:%v get  err:%v", key, err)
		return nil, err
	}
	return result, nil
}
