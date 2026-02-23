package repository

import (
	"context"
	"fmt"
	"time"

	"miyu/internal/config"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
	ctx    context.Context
}

func NewRedisClient(cfg *config.Config) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		
		// 连接池设置
		PoolSize:     10,
		MinIdleConns: 5,
		
		// 超时设置
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		
		// 连接空闲超时
		PoolTimeout: 4 * time.Second,
		ConnMaxIdleTime: 5 * time.Minute,
	})

	ctx := context.Background()

	// 测试连接
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisClient{
		Client: rdb,
		ctx:    ctx,
	}, nil
}

// Set 设置键值对
func (r *RedisClient) Set(key string, value interface{}, expiration time.Duration) error {
	return r.Client.Set(r.ctx, key, value, expiration).Err()
}

// Get 获取键值
func (r *RedisClient) Get(key string) (string, error) {
	return r.Client.Get(r.ctx, key).Result()
}

// Del 删除键
func (r *RedisClient) Del(keys ...string) error {
	return r.Client.Del(r.ctx, keys...).Err()
}

// Exists 检查键是否存在
func (r *RedisClient) Exists(keys ...string) (int64, error) {
	return r.Client.Exists(r.ctx, keys...).Result()
}

// Expire 设置键的过期时间
func (r *RedisClient) Expire(key string, expiration time.Duration) error {
	return r.Client.Expire(r.ctx, key, expiration).Err()
}

// SetNX 仅当键不存在时设置
func (r *RedisClient) SetNX(key string, value interface{}, expiration time.Duration) (bool, error) {
	return r.Client.SetNX(r.ctx, key, value, expiration).Result()
}

// Incr 递增
func (r *RedisClient) Incr(key string) (int64, error) {
	return r.Client.Incr(r.ctx, key).Result()
}

// Decr 递减
func (r *RedisClient) Decr(key string) (int64, error) {
	return r.Client.Decr(r.ctx, key).Result()
}

// HSet 设置哈希字段
func (r *RedisClient) HSet(key string, values ...interface{}) error {
	return r.Client.HSet(r.ctx, key, values...).Err()
}

// HGet 获取哈希字段
func (r *RedisClient) HGet(key, field string) (string, error) {
	return r.Client.HGet(r.ctx, key, field).Result()
}

// HGetAll 获取哈希所有字段
func (r *RedisClient) HGetAll(key string) (map[string]string, error) {
	return r.Client.HGetAll(r.ctx, key).Result()
}

// HDel 删除哈希字段
func (r *RedisClient) HDel(key string, fields ...string) error {
	return r.Client.HDel(r.ctx, key, fields...).Err()
}

// LPush 向列表头部添加元素
func (r *RedisClient) LPush(key string, values ...interface{}) error {
	return r.Client.LPush(r.ctx, key, values...).Err()
}

// RPush 向列表尾部添加元素
func (r *RedisClient) RPush(key string, values ...interface{}) error {
	return r.Client.RPush(r.ctx, key, values...).Err()
}

// LPop 从列表头部弹出元素
func (r *RedisClient) LPop(key string) (string, error) {
	return r.Client.LPop(r.ctx, key).Result()
}

// RPop 从列表尾部弹出元素
func (r *RedisClient) RPop(key string) (string, error) {
	return r.Client.RPop(r.ctx, key).Result()
}

// LLen 获取列表长度
func (r *RedisClient) LLen(key string) (int64, error) {
	return r.Client.LLen(r.ctx, key).Result()
}

// SAdd 向集合添加成员
func (r *RedisClient) SAdd(key string, members ...interface{}) error {
	return r.Client.SAdd(r.ctx, key, members...).Err()
}

// SRem 从集合移除成员
func (r *RedisClient) SRem(key string, members ...interface{}) error {
	return r.Client.SRem(r.ctx, key, members...).Err()
}

// SMembers 获取集合所有成员
func (r *RedisClient) SMembers(key string) ([]string, error) {
	return r.Client.SMembers(r.ctx, key).Result()
}

// SIsMember 判断成员是否在集合中
func (r *RedisClient) SIsMember(key string, member interface{}) (bool, error) {
	return r.Client.SIsMember(r.ctx, key, member).Result()
}

// ZAdd 向有序集合添加成员
func (r *RedisClient) ZAdd(key string, members ...redis.Z) error {
	return r.Client.ZAdd(r.ctx, key, members...).Err()
}

// ZRange 获取有序集合指定范围的成员
func (r *RedisClient) ZRange(key string, start, stop int64) ([]string, error) {
	return r.Client.ZRange(r.ctx, key, start, stop).Result()
}

// ZRangeWithScores 获取有序集合指定范围的成员及分数
func (r *RedisClient) ZRangeWithScores(key string, start, stop int64) ([]redis.Z, error) {
	return r.Client.ZRangeWithScores(r.ctx, key, start, stop).Result()
}

// ZRem 从有序集合移除成员
func (r *RedisClient) ZRem(key string, members ...interface{}) error {
	return r.Client.ZRem(r.ctx, key, members...).Err()
}

// Close 关闭Redis连接
func (r *RedisClient) Close() error {
	return r.Client.Close()
}

// Ping 测试Redis连接
func (r *RedisClient) Ping() error {
	return r.Client.Ping(r.ctx).Err()
}

// FlushDB 清空当前数据库
func (r *RedisClient) FlushDB() error {
	return r.Client.FlushDB(r.ctx).Err()
}

// Keys 查找匹配模式的键
func (r *RedisClient) Keys(pattern string) ([]string, error) {
	return r.Client.Keys(r.ctx, pattern).Result()
}