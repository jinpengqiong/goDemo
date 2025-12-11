# Chat Demo (HTTP + WebSocket)

Minimal聊天系统，演示多用户注册/登录、在线列表、实时聊天和离线消息。Go HTTP + WebSocket 服务端，CLI 客户端。

## 功能点
- 注册、登录（内存存储，演示用）
- WebSocket 实时聊天
- 在线用户列表与上下线广播
- 离线消息存储，下次登录自动下发

## 运行要求
- Go 1.21+
- 至少两个终端：1 个跑服务端，1 个或多个跑客户端

## 快速启动
### 启动服务端
```bash
cd examples/chat
go run ./server
```
监听 `http://localhost:8080`

### 启动客户端
每个用户开一个新终端：
```bash
cd examples/chat
go run ./client
```
按提示输入服务器地址、用户名、密码；首次可选择注册，然后登录。连接后：
- 发送私信：`alice: hello there`
- 查看在线：`/online`
- 退出：`/quit`

启动多个客户端可看到上下线广播与实时聊天。对离线用户发送消息后，TA 下次登录会收到离线消息。

## HTTP/WS 接口
- `POST /register` `{username, password}` → 200 成功，409 重名
- `POST /login` `{username, password}` → 200 `{token}`
- `GET /online` → `{online: []}`
- `GET /ws?token=...` WebSocket 连接

### WebSocket 消息 Envelope
```json
{
  "type": "init|chat|ack|user_online|user_offline|error",
  "from": "sender",
  "to": "recipient",
  "content": "text",
  "online": ["alice", "bob"],
  "offline": [
    {"from":"alice","to":"bob","content":"hi","timestamp":"..."}
  ],
  "ackFor": "bob",
  "ackAt": "timestamp"
}
```

- 客户端发送：`{ "type": "chat", "to": "<user>", "content": "<text>" }`
- 服务端事件：
  - `init`：初始在线用户 + 离线消息
  - `user_online` / `user_offline`：上下线广播
  - `chat`：收到聊天消息
  - `ack`：已接收确认（发给发送者）
  - `error`：错误信息

## 测试提示
- 先为两个不同的用户各启动一个客户端；其中一个先上线，另一个后登录，验证离线消息。
- 如需修改端口或主机，可在客户端提示时输入自定义 `http://host:port`。
