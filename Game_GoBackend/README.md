# 枭塔外贸远征 — Go 后端

Java Spring Boot 后端的 Go 重写版。数据库改用 **SQLite**(纯 Go 驱动, Windows 无需 CGO),
移除 Redis / RabbitMQ / Nacos / Feign(其中仅 token 存储有真实负载, 迁入 SQLite token 表; 其余均为空壳或 demo),
新增**原生 WebSocket 实时房间层**(替代从未实现的 Java 实时层)。

> 📖 范围与设计决策详见 [`docs/PROGRESS.md`](docs/PROGRESS.md)。

## 技术栈

| 组件 | 选型 | 说明 |
|---|---|---|
| HTTP 框架 | Gin | 对齐 Java 各 controller |
| ORM | GORM | AutoMigrate 建表, 支持 SQLite |
| SQLite 驱动 | `glebarez/sqlite` | **纯 Go, 无需 CGO**, Windows `go build` 直接过 |
| 密码哈希 | bcrypt | 与 Java `BCryptPasswordEncoder` 兼容 |
| 令牌 | 不透明随机 token + SQLite `auth_tokens` 表 | 服务端可吊销/刷新轮换/在线状态 |
| 实时层 | 原生 WebSocket (`gorilla/websocket`) | 见下方"实时层说明" |
| 配置 | YAML + 环境变量 | 替代 Nacos |

## 目录结构

```
Game_GoBackend/
├── cmd/server/main.go          # 入口
├── config.yaml                 # 配置
├── internal/
│   ├── config/                 # 配置加载
│   ├── db/                     # SQLite 连接 + AutoMigrate
│   ├── model/                  # GORM 模型(22 张表)
│   ├── dto/                    # 请求/响应结构体(对齐 Java DTO)
│   ├── service/                # 业务逻辑(auth/user/friend/room/content/token)
│   ├── handler/                # Gin 控制器
│   ├── middleware/             # auth 鉴权中间件
│   ├── realtime/               # WebSocket 实时房间层
│   ├── router/                 # 路由注册
│   └── server/                 # HTTP + WS 装配
├── pkg/
│   ├── result/                 # Result[T] 响应封装(含 success)
│   └── errs/                   # 业务异常 + 错误码
├── seed/                       # 静态数据初始化
└── docs/PROGRESS.md            # 进度记录
```

## 快速开始

### 1. 构建 & 运行

```bash
# 设置国内代理(若默认代理不通)
go env -w GOPROXY=https://goproxy.cn,direct
go env -w GOSUMDB=off

# 构建
go build -o wa-server.exe ./cmd/server

# 运行(默认端口 8080, 对齐前端 vite 代理)
./wa-server.exe
# 或指定配置
./wa-server.exe -config config.yaml
```

首次启动会在 `./data/app.db` 创建 SQLite 库并自动建表 + 灌入种子数据(部门/卡牌/BOSS/任务/成就/顾客)。

### 2. 配置

`config.yaml` 全部项均可被环境变量覆盖(前缀 `WA_`, `.`→`_`):

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `WA_SERVER_PORT` | 8080 | HTTP 端口 |
| `WA_SERVER_MODE` | debug | debug/release/test |
| `WA_DB_PATH` | ./data/app.db | SQLite 文件路径 |
| `WA_AUTH_ACCESS_TOKEN_TTL` | 30m | access token 有效期 |
| `WA_AUTH_REFRESH_TOKEN_TTL` | 168h | refresh token 有效期(7天) |
| `WA_REALTIME_ENABLED` | true | WebSocket 实时层开关 |

### 3. 验证

```bash
# 健康检查
curl http://localhost:8080/health
# 注册
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"password123"}'
```

## API 概览

响应统一封装(对齐前端 `client.ts` 的 `ApiResponse<T>`):
```json
{ "code": 200, "message": "success", "success": true, "data": {...}, "timestamp": 1690000000000 }
```

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| POST | `/api/auth/register` | - | 注册 |
| POST | `/api/auth/login` | - | 登录 |
| POST | `/api/auth/refresh` | - | 刷新令牌 |
| POST | `/api/auth/logout` | Bearer | 登出 |
| GET  | `/api/auth/me` | Bearer | 当前用户 |
| GET  | `/api/users/{id}/profile` | Bearer | 用户资料 |
| PUT  | `/api/users/me/profile` | Bearer | 更新资料 |
| GET  | `/api/users/{id}/stats` | Bearer | 游戏统计 |
| GET  | `/api/friends` | Bearer | 好友列表 |
| POST | `/api/friends/request` | Bearer | 发起好友请求 |
| PUT  | `/api/friends/{id}/accept` | Bearer | 接受好友 |
| DELETE | `/api/friends/{id}` | Bearer | 删除好友 |
| POST | `/api/rooms/invites` | Bearer | 房间邀请 |
| POST | `/api/rooms/invites/{id}/accept` | Bearer | 接受邀请 |
| POST | `/api/rooms/invites/{id}/reject` | Bearer | 拒绝邀请 |
| GET  | `/api/tasks` | - | 任务列表 |
| GET  | `/api/achievements` | - | 成就定义 |
| GET  | `/api/achievements/me` | Bearer | 我的成就进度 |
| GET  | `/api/customers/current` | - | 当前顾客(加权随机) |
| GET  | `/api/customers` | - | 顾客列表 |

鉴权: 请求头 `Authorization: Bearer <token>`。

## 实时层说明(重要)

原计划用 `zishang520/socket.io`(Go 版 Socket.IO v5 服务端)以兼容前端 `socket.io-client`。
但该库依赖 `webtransport-go` → `quic-go`,版本耦合在 Windows 上无法稳定编译
(quic-go v0.59 改了 `ConnectionTracingID`/`http3.Conn` API, 降级又与 qpack 冲突)。

考虑到前端 `Game_Frontend/src/utils/socket.ts` **目前是已定义但未被任何页面 import 的脚手架**,
改用 **原生 WebSocket + JSON 信封** 是最务实方案。

### 前端切换

需要把 `socket.ts` 从 `socket.io-client` 改为原生 WebSocket:

```ts
// 新的 socket.ts(示意)
const ws = new WebSocket(`ws://localhost:8080/ws?token=${getToken()}`)
function send(event: string, data: unknown) {
  ws.send(JSON.stringify({ event, data }))
}
ws.onmessage = (e) => {
  const { event, data } = JSON.parse(e.data)
  // 按 event 分发到 room/match/game/result 处理
}
```

### WebSocket 事件契约

连接: `ws://<host>:8080/ws?token=<accessToken>`

收发都是 JSON: `{ "event": "<name>", "data": {...} }`

**Room 事件** (`socket.ts` ROOM_EVENTS):
- `room:create` → 返回 `{ roomCode, host }`
- `room:join` 发 `{ roomCode }` → 广播 `room:playerJoin`
- `room:playerLeave` 发 `{ roomCode }` → 广播 `room:playerLeave`

**Match 事件** (MATCH_EVENTS):
- `match:invite` 发 `{ friendId }` → 向对方推 `match:invited`
- `match:accept` 发 `{ fromUserId }` → 双方收 `match:matched { roomCode, player1, player2 }`
- `match:decline` / `match:cancelled` → 通知对方

**Game 事件** (GAME_EVENTS, 脚手架: 广播给同房间):
- `game:playCard` / `game:shopBuy` / `game:bossAction` / `game:shieldChange` / `game:syncState`

**Result 事件** (RESULT_EVENTS):
- `result:gameOver` 广播
- `result:replayData` echo 占位

> ⚠️ Game/Result 事件为**脚手架级实现**(广播/echo), 不含完整对局回合结算
> (出牌伤害计算/BOSS 行动/胜负判定)。如需完整对局引擎, 见 `docs/PROGRESS.md` 的后续工作。

## 测试

```bash
go test ./...
```

覆盖: 注册/登录/刷新轮换/登出吊销/好友请求-接受-删除全流程/在线状态/响应封装。
测试用内存 SQLite, 无文件依赖。

## 与 Java 后端的差异

| 维度 | Java | Go |
|---|---|---|
| 数据库 | MySQL 8 | SQLite(WAL 模式) |
| 令牌存储 | Redis | SQLite `auth_tokens` 表 |
| 消息队列 | RabbitMQ(1个 demo 事件) | 删除(用 goroutine/channel 即可) |
| 服务发现/配置 | Nacos | 本地 YAML + 环境变量 |
| 微服务调用 | Feign(目标服务不存在) | 删除 |
| 实时层 | 未实现 | 原生 WebSocket |
| 响应封装 | `{code,message,data,timestamp}` | 额外加 `success`(对齐前端) |

完整差异与决策记录见 [`docs/PROGRESS.md`](docs/PROGRESS.md)。
