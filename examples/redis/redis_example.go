package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	fmt.Println("=== Go Redis 基本使用示例 ===\n")

	// 1. 创建 Redis 客户端连接
	fmt.Println("1. 连接 Redis")
	rdb := connectRedis()
	defer rdb.Close()

	ctx := context.Background()

	// 2. 基本字符串操作
	fmt.Println("\n2. 字符串操作 (String)")
	stringOperations(ctx, rdb)

	// 3. 列表操作
	fmt.Println("\n3. 列表操作 (List)")
	listOperations(ctx, rdb)

	// 4. 哈希操作
	fmt.Println("\n4. 哈希操作 (Hash)")
	hashOperations(ctx, rdb)

	// 5. 集合操作
	fmt.Println("\n5. 集合操作 (Set)")
	setOperations(ctx, rdb)

	// 6. 有序集合操作
	fmt.Println("\n6. 有序集合操作 (Sorted Set)")
	sortedSetOperations(ctx, rdb)

	// 7. 过期时间操作
	fmt.Println("\n7. 过期时间操作")
	expirationOperations(ctx, rdb)

	// 8. 批量操作
	fmt.Println("\n8. 批量操作")
	batchOperations(ctx, rdb)

	// 9. 管道操作
	fmt.Println("\n9. 管道操作 (Pipeline)")
	pipelineOperations(ctx, rdb)

	// 10. 清理测试数据
	fmt.Println("\n10. 清理测试数据")
	cleanup(ctx, rdb)

	fmt.Println("\n=== 完成 ===")
}

// connectRedis 创建 Redis 客户端连接
func connectRedis() *redis.Client {
	ctx := context.Background()

	// 使用连接池创建 Redis 客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:            "localhost:6379", // Redis 服务器地址
		Password:        "",               // 密码，如果没有设置则为空
		DB:              0,                // 使用默认数据库
		PoolSize:        20,               // 最大连接数
		MinIdleConns:    5,                // 预热的空闲连接数
		ConnMaxIdleTime: 5 * time.Minute,  // 连接最大空闲时间
	})

	// 测试连接
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("无法连接到 Redis: %v\n请确保 Redis 服务器正在运行", err)
	}

	stats := rdb.PoolStats()
	fmt.Printf("✓ 成功连接到 Redis (连接池: active=%d idle=%d)\n", stats.TotalConns, stats.IdleConns)
	return rdb
}

// stringOperations 字符串操作示例
func stringOperations(ctx context.Context, rdb *redis.Client) {
	key := "user:name"

	// SET - 设置值
	err := rdb.Set(ctx, key, "张三", 0).Err()
	if err != nil {
		log.Printf("SET 失败: %v", err)
		return
	}
	fmt.Printf("  SET %s = 张三\n", key)

	// GET - 获取值
	val, err := rdb.Get(ctx, key).Result()
	if err != nil {
		log.Printf("GET 失败: %v", err)
		return
	}
	fmt.Printf("  GET %s = %s\n", key, val)

	// SETNX - 仅在键不存在时设置
	success, err := rdb.SetNX(ctx, "user:age", "25", 0).Result()
	if err != nil {
		log.Printf("SETNX 失败: %v", err)
		return
	}
	fmt.Printf("  SETNX user:age = 25 (成功: %v)\n", success)

	// INCR - 递增
	count, err := rdb.Incr(ctx, "counter").Result()
	if err != nil {
		log.Printf("INCR 失败: %v", err)
		return
	}
	fmt.Printf("  INCR counter = %d\n", count)

	// APPEND - 追加字符串
	length, err := rdb.Append(ctx, key, " - 程序员").Result()
	if err != nil {
		log.Printf("APPEND 失败: %v", err)
		return
	}
	fmt.Printf("  APPEND %s, 新长度 = %d\n", key, length)
	val, _ = rdb.Get(ctx, key).Result()
	fmt.Printf("  更新后的值: %s\n", val)
}

// listOperations 列表操作示例
func listOperations(ctx context.Context, rdb *redis.Client) {
	key := "tasks"

	// LPUSH - 从左侧推入
	err := rdb.LPush(ctx, key, "任务1", "任务2", "任务3").Err()
	if err != nil {
		log.Printf("LPUSH 失败: %v", err)
		return
	}
	fmt.Printf("  LPUSH %s = [任务1, 任务2, 任务3]\n", key)

	// LRANGE - 获取列表范围
	items, err := rdb.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		log.Printf("LRANGE 失败: %v", err)
		return
	}
	fmt.Printf("  LRANGE %s = %v\n", key, items)

	// RPUSH - 从右侧推入
	err = rdb.RPush(ctx, key, "任务4").Err()
	if err != nil {
		log.Printf("RPUSH 失败: %v", err)
		return
	}
	fmt.Printf("  RPUSH %s = 任务4\n", key)

	// LLEN - 获取列表长度
	length, err := rdb.LLen(ctx, key).Result()
	if err != nil {
		log.Printf("LLEN 失败: %v", err)
		return
	}
	fmt.Printf("  LLEN %s = %d\n", key, length)

	// LPOP - 从左侧弹出
	item, err := rdb.LPop(ctx, key).Result()
	if err != nil {
		log.Printf("LPOP 失败: %v", err)
		return
	}
	fmt.Printf("  LPOP %s = %s\n", key, item)
}

// hashOperations 哈希操作示例
func hashOperations(ctx context.Context, rdb *redis.Client) {
	key := "user:1001"

	// HSET - 设置哈希字段
	err := rdb.HSet(ctx, key, map[string]interface{}{
		"name":  "李四",
		"age":   "28",
		"email": "lisi@example.com",
	}).Err()
	if err != nil {
		log.Printf("HSET 失败: %v", err)
		return
	}
	fmt.Printf("  HSET %s {name, age, email}\n", key)

	// HGET - 获取哈希字段
	name, err := rdb.HGet(ctx, key, "name").Result()
	if err != nil {
		log.Printf("HGET 失败: %v", err)
		return
	}
	fmt.Printf("  HGET %s name = %s\n", key, name)

	// HGETALL - 获取所有字段
	all, err := rdb.HGetAll(ctx, key).Result()
	if err != nil {
		log.Printf("HGETALL 失败: %v", err)
		return
	}
	fmt.Printf("  HGETALL %s = %v\n", key, all)

	// HINCRBY - 递增哈希字段
	age, err := rdb.HIncrBy(ctx, key, "age", 1).Result()
	if err != nil {
		log.Printf("HINCRBY 失败: %v", err)
		return
	}
	fmt.Printf("  HINCRBY %s age +1 = %d\n", key, age)
}

// setOperations 集合操作示例
func setOperations(ctx context.Context, rdb *redis.Client) {
	key1 := "tags:article1"
	key2 := "tags:article2"

	// SADD - 添加集合成员
	err := rdb.SAdd(ctx, key1, "Go", "Redis", "编程").Err()
	if err != nil {
		log.Printf("SADD 失败: %v", err)
		return
	}
	fmt.Printf("  SADD %s = [Go, Redis, 编程]\n", key1)

	err = rdb.SAdd(ctx, key2, "Redis", "数据库", "缓存").Err()
	if err != nil {
		log.Printf("SADD 失败: %v", err)
		return
	}
	fmt.Printf("  SADD %s = [Redis, 数据库, 缓存]\n", key2)

	// SMEMBERS - 获取所有成员
	members, err := rdb.SMembers(ctx, key1).Result()
	if err != nil {
		log.Printf("SMEMBERS 失败: %v", err)
		return
	}
	fmt.Printf("  SMEMBERS %s = %v\n", key1, members)

	// SINTER - 交集
	intersection, err := rdb.SInter(ctx, key1, key2).Result()
	if err != nil {
		log.Printf("SINTER 失败: %v", err)
		return
	}
	fmt.Printf("  SINTER (%s, %s) = %v\n", key1, key2, intersection)

	// SUNION - 并集
	union, err := rdb.SUnion(ctx, key1, key2).Result()
	if err != nil {
		log.Printf("SUNION 失败: %v", err)
		return
	}
	fmt.Printf("  SUNION (%s, %s) = %v\n", key1, key2, union)
}

// sortedSetOperations 有序集合操作示例
func sortedSetOperations(ctx context.Context, rdb *redis.Client) {
	key := "leaderboard"

	// ZADD - 添加有序集合成员（分数，成员）
	err := rdb.ZAdd(ctx, key, redis.Z{
		Score:  100,
		Member: "玩家A",
	}, redis.Z{
		Score:  200,
		Member: "玩家B",
	}, redis.Z{
		Score:  150,
		Member: "玩家C",
	}).Err()
	if err != nil {
		log.Printf("ZADD 失败: %v", err)
		return
	}
	fmt.Printf("  ZADD %s = [(100, 玩家A), (200, 玩家B), (150, 玩家C)]\n", key)

	// ZRANGE - 按排名获取（升序）
	rankings, err := rdb.ZRange(ctx, key, 0, -1).Result()
	if err != nil {
		log.Printf("ZRANGE 失败: %v", err)
		return
	}
	fmt.Printf("  ZRANGE %s (升序) = %v\n", key, rankings)

	// ZREVRANGE - 按排名获取（降序）
	rankings, err = rdb.ZRevRange(ctx, key, 0, -1).Result()
	if err != nil {
		log.Printf("ZREVRANGE 失败: %v", err)
		return
	}
	fmt.Printf("  ZREVRANGE %s (降序) = %v\n", key, rankings)

	// ZSCORE - 获取成员分数
	score, err := rdb.ZScore(ctx, key, "玩家B").Result()
	if err != nil {
		log.Printf("ZSCORE 失败: %v", err)
		return
	}
	fmt.Printf("  ZSCORE %s 玩家B = %.0f\n", key, score)
}

// expirationOperations 过期时间操作示例
func expirationOperations(ctx context.Context, rdb *redis.Client) {
	key := "session:token123"

	// SET with expiration - 设置值并指定过期时间
	err := rdb.Set(ctx, key, "session_data", 10*time.Second).Err()
	if err != nil {
		log.Printf("SET with expiration 失败: %v", err)
		return
	}
	fmt.Printf("  SET %s (过期时间: 10秒)\n", key)

	// TTL - 获取剩余过期时间
	ttl, err := rdb.TTL(ctx, key).Result()
	if err != nil {
		log.Printf("TTL 失败: %v", err)
		return
	}
	fmt.Printf("  TTL %s = %v\n", key, ttl)

	// EXPIRE - 设置过期时间
	err = rdb.Expire(ctx, key, 30*time.Second).Err()
	if err != nil {
		log.Printf("EXPIRE 失败: %v", err)
		return
	}
	fmt.Printf("  EXPIRE %s = 30秒\n", key)

	// PERSIST - 移除过期时间
	success, err := rdb.Persist(ctx, key).Result()
	if err != nil {
		log.Printf("PERSIST 失败: %v", err)
		return
	}
	fmt.Printf("  PERSIST %s (成功: %v)\n", key, success)
}

// batchOperations 批量操作示例
func batchOperations(ctx context.Context, rdb *redis.Client) {
	// MGET - 批量获取
	keys := []string{"user:name", "user:age", "counter"}
	values, err := rdb.MGet(ctx, keys...).Result()
	if err != nil {
		log.Printf("MGET 失败: %v", err)
		return
	}
	fmt.Printf("  MGET %v = %v\n", keys, values)

	// MSET - 批量设置
	err = rdb.MSet(ctx, "key1", "value1", "key2", "value2", "key3", "value3").Err()
	if err != nil {
		log.Printf("MSET 失败: %v", err)
		return
	}
	fmt.Printf("  MSET {key1: value1, key2: value2, key3: value3}\n")
}

// pipelineOperations 管道操作示例（提高性能）
func pipelineOperations(ctx context.Context, rdb *redis.Client) {
	pipe := rdb.Pipeline()

	// 在管道中添加多个命令
	pipe.Set(ctx, "pipeline:key1", "value1", 0)
	pipe.Set(ctx, "pipeline:key2", "value2", 0)
	pipe.Incr(ctx, "pipeline:counter")
	pipe.Get(ctx, "pipeline:key1")

	// 执行所有命令
	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Printf("Pipeline 执行失败: %v", err)
		return
	}

	fmt.Printf("  Pipeline 执行了 4 个命令\n")
	fmt.Printf("  ✓ 使用 Pipeline 可以批量执行命令，减少网络往返次数\n")
}

// cleanup 清理测试数据
func cleanup(ctx context.Context, rdb *redis.Client) {
	keys := []string{
		"user:name", "user:age", "counter", "tasks",
		"user:1001", "tags:article1", "tags:article2",
		"leaderboard", "session:token123",
		"key1", "key2", "key3",
		"pipeline:key1", "pipeline:key2", "pipeline:counter",
	}

	deleted, err := rdb.Del(ctx, keys...).Result()
	if err != nil {
		log.Printf("清理失败: %v", err)
		return
	}

	fmt.Printf("  删除了 %d 个测试键\n", deleted)
}
