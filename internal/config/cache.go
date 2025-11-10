package config

import (
	"StockManagementServer/pkg/helper"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type Cache struct {
	config Redis
	client *redis.Client
}

var ctx context.Context
var cache *Cache

func InitCache(context context.Context) {
	ctx = context
	conf := GetRedis()
	client := redis.NewClient(&redis.Options{
		Addr:     conf.Host + ":" + conf.Port,
		Password: conf.Password,
		DB:       conf.Database,
		PoolSize: 50000,
	})

	cache = &Cache{
		client: client,
		config: conf,
	}
}

func GetCacheClient() *Cache {
	return cache
}

func (c *Cache) SaveCache(key string, value interface{}, lifetime time.Duration) error {
	if c == nil || c.client == nil {
		return errors.New("cache not initialized")
	}

	if lifetime == 0 {
		lifetime = 60 * time.Minute
	}

	key = fmt.Sprintf("%s:%s", c.config.Prefix, key)

	err := c.client.Set(ctx, key, value, lifetime).Err()
	if err != nil {
		helper.Exception(err)
		return err
	}
	return nil
}

func (c *Cache) ReadCache(key string) ([]byte, error) {
	if cache == nil {
		return nil, errors.New("cache not initialized")
	}

	key = fmt.Sprintf("%s:%s", c.config.Prefix, key)
	val, err := cache.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	return val, nil
}

func (c *Cache) ScanCache(scanKey string) ([]string, error) {
	if cache == nil {
		return nil, errors.New("cache not initialized")
	}

	var keysResult []string
	var cursor uint64
	var keys []string
	var err error

	for {
		scanKey = fmt.Sprintf("*%s*", scanKey)
		keysResult, cursor, err = cache.client.Scan(ctx, cursor, scanKey, 10).Result()
		if err != nil {
			return nil, err
		}
		keys = append(keys, keysResult...)

		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

func (c *Cache) MReadCache(keys ...string) ([][]byte, error) {
	if cache == nil {
		return nil, errors.New("cache not initialized")
	}

	if len(keys) == 0 {
		return [][]byte{}, nil
	}

	val, err := cache.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	byteVal := make([][]byte, len(val))
	for i, v := range val {
		if v == nil {
			byteVal[i] = nil // Handle nil values properly
		} else {
			byteVal[i] = []byte(v.(string))
		}
	}

	return byteVal, nil
}

func (c *Cache) DeleteCache(keys ...string) error {
	if cache == nil {
		return errors.New("cache not initialized")
	}

	if len(keys) == 0 {
		return nil
	}

	for i, key := range keys {
		keys[i] = fmt.Sprintf("%s:%s", c.config.Prefix, key)
	}

	err := cache.client.Del(ctx, keys...).Err()
	if err != nil {
		return err
	}
	return nil
}

func (c *Cache) CheckCacheHealth() error {
	if cache == nil {
		return errors.New("cache not initialized")
	}

	_, err := cache.client.Ping(ctx).Result()
	if err != nil {
		return err
	}
	return nil
}

func (c *Cache) CountCache() (int64, error) {
	if cache == nil {
		return 0, errors.New("cache not initialized")
	}

	count, err := cache.client.DBSize(ctx).Result()
	if err != nil {
		return 0, err
	}
	return count, nil
}
