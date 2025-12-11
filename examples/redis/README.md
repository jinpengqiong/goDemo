# Redis 在 Go 中的基本使用

本示例展示了如何使用 Go 语言操作 Redis 数据库。

## 前置要求

1. **安装 Redis 服务器**
   ```bash
   # macOS
   brew install redis
   brew services start redis

   # Ubuntu/Debian
   sudo apt-get install redis-server
   sudo systemctl start redis

   # 或使用 Docker
   docker run -d -p 6379:6379 redis:latest
   ```

2. **安装 Go Redis 客户端库**
   ```bash
   go get github.com/redis/go-redis/v9
   ```

## 运行示例

```bash
cd examples/redis
go run redis_example.go
```

## 示例内容

### 1. 连接 Redis
- 创建 Redis 客户端连接
- 测试连接是否成功

### 2. 字符串操作 (String)
- `SET` - 设置值
- `GET` - 获取值
- `SETNX` - 仅在键不存在时设置
- `INCR` - 递增
- `APPEND` - 追加字符串

### 3. 列表操作 (List)
- `LPUSH` - 从左侧推入
- `RPUSH` - 从右侧推入
- `LRANGE` - 获取列表范围
- `LLEN` - 获取列表长度
- `LPOP` - 从左侧弹出

### 4. 哈希操作 (Hash)
- `HSET` - 设置哈希字段
- `HGET` - 获取哈希字段
- `HGETALL` - 获取所有字段
- `HINCRBY` - 递增哈希字段

### 5. 集合操作 (Set)
- `SADD` - 添加集合成员
- `SMEMBERS` - 获取所有成员
- `SINTER` - 交集
- `SUNION` - 并集

### 6. 有序集合操作 (Sorted Set)
- `ZADD` - 添加有序集合成员
- `ZRANGE` - 按排名获取（升序）
- `ZREVRANGE` - 按排名获取（降序）
- `ZSCORE` - 获取成员分数

### 7. 过期时间操作
- `SET` with expiration - 设置值并指定过期时间
- `TTL` - 获取剩余过期时间
- `EXPIRE` - 设置过期时间
- `PERSIST` - 移除过期时间

### 8. 批量操作
- `MGET` - 批量获取
- `MSET` - 批量设置

### 9. 管道操作 (Pipeline)
- 批量执行多个命令，减少网络往返次数，提高性能

## 连接配置

默认连接配置：
- 地址: `localhost:6379`
- 密码: 无
- 数据库: 0

如需修改，请编辑 `connectRedis()` 函数中的配置（已启用连接池，可按需调整池参数）：

```go
rdb := redis.NewClient(&redis.Options{
    Addr:            "localhost:6379",
    Password:        "your_password",  // 如果有密码
    DB:              0,
    PoolSize:        20,               // 最大连接数
    MinIdleConns:    5,                // 预热的空闲连接
    ConnMaxIdleTime: 5 * time.Minute,  // 连接最大空闲时间
})
```

## 常用场景

### 缓存
```go
// 设置缓存（30分钟过期）
rdb.Set(ctx, "cache:key", "value", 30*time.Minute)

// 获取缓存
val, err := rdb.Get(ctx, "cache:key").Result()
```

### 会话存储
```go
// 存储会话（1小时过期）
rdb.Set(ctx, "session:user123", sessionData, 1*time.Hour)
```

### 计数器
```go
// 递增计数
count := rdb.Incr(ctx, "page:views").Val()
```

### 排行榜
```go
// 添加分数
rdb.ZAdd(ctx, "leaderboard", redis.Z{Score: 100, Member: "player1"})

// 获取前10名
top10 := rdb.ZRevRange(ctx, "leaderboard", 0, 9).Val()
```

## 性能优化建议

1. **使用 Pipeline** - 批量执行多个命令
2. **使用连接池** - 默认已启用，可通过 `PoolSize` 配置
3. **合理设置过期时间** - 避免内存泄漏
4. **使用批量操作** - `MGET`、`MSET` 等

## 错误处理

所有 Redis 操作都可能返回错误，务必检查：

```go
val, err := rdb.Get(ctx, "key").Result()
if err == redis.Nil {
    // 键不存在
} else if err != nil {
    // 其他错误
} else {
    // 成功
}
```

## 更多资源

- [go-redis 官方文档](https://redis.uptrace.dev/)
- [Redis 命令参考](https://redis.io/commands)
- [Redis 数据类型](https://redis.io/topics/data-types)

