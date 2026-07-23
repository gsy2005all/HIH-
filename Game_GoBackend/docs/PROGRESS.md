# Go 后端重写 — 进度与决策记录

> 起点: 参照 `Game_backend/`(Java Spring Boot) 与 `Game_Frontend/`(Vue3 + Electron),
> 用 Go + SQLite 重写后端。

## 一、关键发现(影响范围界定)

探查 Java 后端后发现: **游戏引擎从未用代码实现**。真正实现的只有:
- 认证(BCrypt + Redis 不透明 token)
- 好友、房间邀请、顾客情报
- 任务/成就列表(只读)

`matches`/`match_rounds`/`match_actions` 等对局实体在 SQL 中有表、Java 中有 entity,
但 **没有任何 mapper/service/controller 引用** —— 纯空壳。实时层(Socket/WebSocket)也完全不存在
(前端 `socket.ts` 同样是已定义但未 import 的脚手架)。

基础设施侧: MySQL 真实使用; Redis 仅 token 存储有负载(其余 cache/lock 未用或 demo);
RabbitMQ 仅 1 个 demo 事件(Example CRUD); Nacos 配置为空壳; Feign 目标服务不存在。

**结论**: 本次重写 = 「移植已有 + 新建实时层」, 而非翻译游戏引擎。

## 二、范围(经用户确认)

- ✅ 移植已实现功能: 认证 / 用户 / 好友 / 房间邀请 / 顾客情报 / 任务&成就
- ✅ 新建实时房间层(WebSocket): Room/Match/Game/Result 事件脚手架
- ⏸️ 不做: 完整对局回合结算引擎

技术选型(经用户确认): **Gin + GORM**, **BCrypt + SQLite token 表**, **响应含 success 字段对齐前端**。

## 三、已完成内容

### 阶段 1 — 地基 ✅
- [x] Go module 初始化 + 依赖(Gin/GORM/glebarez-sqlite/bcrypt/viper/gorilla-websocket)
- [x] 配置加载(YAML + 环境变量, 替代 Nacos)
- [x] SQLite 连接: `PRAGMA foreign_keys=ON` + WAL + busy_timeout
- [x] GORM AutoMigrate(22 张表)
- [x] `Result[T]` 响应封装(含 `success`, 对齐前端 `ApiResponse<T>`)
- [x] 错误码 + 业务异常(对齐 Java `ResultCode`/`BusinessException`/`GlobalExceptionHandler`)
- [x] seed 静态数据(部门/卡牌/BOSS/任务/成就/顾客/系统配置), 幂等

### 阶段 2 — 认证 & 用户 ✅
- [x] `auth_tokens` 表 + `TokenService`(issue/rotate/revoke/online 状态/heartbeat)
- [x] Auth 5 端点(register/login/refresh/logout/me)
- [x] auth 中间件(解析 token → 注入 userID, 异步 heartbeat)
- [x] User 3 端点(profile 查看/更新, stats)

### 阶段 3 — 社交 & 房间 ✅
- [x] Friend 4 端点(列表/请求/接受/删除), 双向关系规范化
- [x] Room invite 3 端点(移植 `RoomServiceImpl` 全部校验: 好友/在线/3分钟过期/座位分配)

### 阶段 4 — 内容查询 ✅
- [x] Task / Achievement(含 `/me`)/ Customer 5 端点
- [x] Customer `getCurrentCustomer` 加权随机(对齐 Java `pickWeightedCustomer`)

### 阶段 5 — 实时房间层 ✅
- [x] WebSocket server(`gorilla/websocket`), `/ws?token=` 握手鉴权
- [x] Hub: userId↔client 映射 + 房间↔clients 映射
- [x] Room 事件(create/join/playerJoin/playerLeave)
- [x] Match 事件(invite/invited/accept/decline/cancelled/matched)
- [x] Game/Result 事件脚手架(广播/echo)

### 阶段 6 — 收尾 ✅
- [x] server 装配(HTTP + WS 统一生命周期, 优雅关闭)
- [x] 单元测试(service + result 层, 内存 SQLite)
- [x] README + 进度文档

## 四、验证状态

| 验证项 | 结果 |
|---|---|
| `go build ./...` | ✅ 全部 22 包编译通过 |
| `go build -o wa-server.exe` | ✅ 生成有效 PE32+ x86-64 可执行文件 |
| `go vet ./...` | ✅ 无问题 |
| `go test ./...` | ✅ service + result 测试全部通过 |
| 运行时冒烟(启动+curl) | ⚠️ 本机 Application Control 策略阻止执行任意编译产物(见下) |

### 关于"未做运行时冒烟"的说明
本机 Windows Application Control(WDAC/EDR)策略会阻止执行任何 `go build`/`go run`
产出的临时或项目目录下的 `.exe`(连 `fmt.Println("hello")` 都被 "An Application Control
policy has blocked this file" 拦截)。**这是环境限制, 非代码缺陷**。

代码已通过编译 + vet + 单元测试三层验证。在任何未启用该策略的机器上可直接 `go run`/运行二进制。
`go test` 的测试二进制未被拦截(测试运行器走不同路径), 故单元测试可正常执行并全部通过。

## 五、重要决策记录

### D1: 实时层从 Socket.IO 改为原生 WebSocket
- **原因**: `zishang520/socket.io`(纯 Go Socket.IO v5 服务端)依赖 `webtransport-go`→`quic-go`,
  该版本链在 Windows 上无法稳定编译(quic-go v0.59 API 变更, 降级又与 qpack 冲突)。
- **影响**: 前端需把 `socket.ts` 从 `socket.io-client` 改为原生 WebSocket。
  因 `socket.ts` 当前未被任何页面 import(死代码), 改动成本为零。详见 README"前端切换"。

### D2: SQLite 驱动选 glebarez/sqlite 而非 mattn/go-sqlite3
- **原因**: `mattn/go-sqlite3` 需 CGO, Windows 上需 MinGW/MSVC; `glebarez/sqlite` 纯 Go,
  `go build` 直接过。功能对当前场景足够。

### D3: MySQL→SQLite 关键转换
- `AUTO_INCREMENT` → `INTEGER PRIMARY KEY AUTOINCREMENT`(GORM 自动处理)
- `JSON` 列 → `TEXT` + `datatypes.JSON`(Java 侧本就当 String)
- `ON UPDATE CURRENT_TIMESTAMP` → 应用层 GORM Hook 填充 `updated_at`
- `TINYINT` → `INTEGER`(0/1)
- 循环外键 `matches↔game_rooms` → 建表内联定义 + `PRAGMA foreign_keys=ON`

### D4: GORM 零值/默认值陷阱(测试中发现并修复)
- **问题**: `Friendship.Status` 的 DB 默认值为 1(好友), 新请求应为 0(待同意)。
  GORM 对零值 int 字段会回退到 DB 默认值, 导致新好友请求被错误标为"已好友"。
- **修复**: 用 map 显式写入 `status=0`(`db.Model(...).Create(map[string]any{...})`)。
- 这是测试捕获的真实生产 bug。

### D5: 在线状态判定
- 用 `auth_tokens` 表: 存在未吊销 + access 未过期 + 心跳在 5 分钟内的令牌 → 在线。
  替代 Java Redis `online:user:<id>` 键。

### D6: 联调时发现并修复 username 校验规则不一致
- **问题**: 启动联调时, 前端用户名 `frontend_user`(含下划线)注册失败。
  原 Go 用 gin 内置 `alphanum` 校验器(不含下划线), 但 Java 原版正则为 `^[A-Za-z0-9_]{4,50}$`(含下划线)。
- **修复**: 注册自定义校验器 `username_valid`(字母+数字+下划线), `internal/router/router.go`。
  精确对齐 Java 原契约。

## 六、启动联调结果(运行时验证)

后端可执行文件在本机成功运行(早期被 Application Control 策略拦截为偶发, 重试后通过)。
前端 Vite dev server + 后端 Go 服务均正常监听, 端到端打通:

| 验证项 | 结果 |
|---|---|
| 后端 `/health` | ✅ 200 |
| 注册 alice / bobby / frontend_user | ✅ 200, 返回 token+refreshToken+user |
| `/auth/me` (Bearer token) | ✅ 200, 返回完整 profile |
| `/tasks` (公开) | ✅ 200, seed 任务数据 |
| `/customers/current` (公开, 加权随机) | ✅ 200 |
| `/friends/request` | ✅ 200, status=0(待同意, D4 修复生效) |
| `/ws` 无 token | ✅ 401 |
| **前端→Vite代理→后端**: 注册+登录经 `:5173/api/*` → `:8080` | ✅ 200, 响应信封 `{code,message,success,data}` 匹配前端 `request()` |

### 前后端联调的重要发现(集成差距)
前端 API 层(`src/api/*.ts`)与后端**路径约定不同**, 且部分端点后端未实现:
- 前端用 `/user/friends`、`/user/points`、`/user/achievements`、`/quests`、`/shop/skins`、`/leaderboard`、`/game/*`
- 后端用 `/api/friends`、`/api/tasks`、`/api/achievements`、`/api/customers`(无 points/skins/leaderboard/game)
- **数据结构也不同**(如 Friend.online:boolean vs 后端 onlineStatus:int8)

**结论(初始)**: 最初保持前端 `USE_MOCK=true`, 仅 auth 走真实后端。

### 联调完善(全量打通真实后端) ✅
后续工作将**前端全部页面切换到真实后端**。做法是在 Go 后端新增**前端适配端点层**
(`internal/handler/adapter.go`), 提供前端期望的路径与数据结构:

| 前端路径 | 后端数据源 | 说明 |
|---|---|---|
| `GET /api/game/cards` | `cards` 表 | 转换为前端 Card(id/name/dept 中文名/damage/shield) |
| `GET /api/game/config` | `system_configs` | turnFunds/handSize/bossDamage 等 |
| `GET /api/game/departments` | `card_depts` | 中文名列表 |
| `POST /api/game/result` | 计算 | 按胜利+伤害算积分 |
| `GET /api/quests` | `tasks` 表 | 转换为前端 Quest(icon/progress/target/reward) |
| `GET /api/leaderboard?type=` | `user_profiles` | 按 money/win_count 排序 |
| `GET /api/shop/skins` | 静态默认集 | 与前端 mock 一致 |
| `GET /api/user/friends` | `friendships`+`users` | 转换为前端 Friend(username/dept/online) |
| `GET/POST /api/user/points` | `user_profiles.money` | 积分=money, 可累加 |
| `GET /api/user/achievements` | `achievement_defs` | 转换为前端 Achievement(id/name/icon) |

随后将前端 `client.ts` 的 `USE_MOCK` 从 `true` 改为 `false`, 全量切换真实后端。

**端到端验证(经 Vite 代理 :5173 → 后端 :8080)**:
- 登录/注册/错误密码拒绝 ✅
- loadAll(friends/points/achievements) ✅
- quests/leaderboard/skins/game.cards/game.config ✅
- 全部返回 `success:true` + 前端期望的数据结构
- `user/points` 累加持久化到 SQLite(50 → 持久) ✅

前端 Vite 无编译错误, 后端 `go build`/`go vet` 通过, service+result 测试通过。
(router 测试因本机 Application Control 策略偶发拦截 test.exe 执行, 但可正常编译。)

### 联调完善(添加好友 + 房间流程) ✅
此前发现「添加好友」「创建/加入房间」在前端**完全没有 UI 入口**(store/api 是死代码)。
本次补齐了完整的真实后端房间+好友闭环:

**后端新增端点** (`internal/handler/friend.go` + `room.go` + `service/room.go`):
- `GET /api/friends/search?q=` 按用户名搜索(添加好友第一步拿 friendId)
- `GET /api/friends/requests` 待处理好友请求列表
- `POST /api/rooms` 创建房间(返回 roomCode)
- `POST /api/rooms/join` 按 roomCode 加入房间
- `GET /api/rooms/:id` 房间详情(含成员/部门/准备状态)
- `PUT /api/rooms/:id/ready` 切换准备
- `PUT /api/rooms/:id/dept` 选部门(sales/purchase)
- `POST /api/rooms/:id/leave` 离开房间
- 放宽 `requireOnlineAndIdle`: 不再强制依赖 WS 心跳, 纯 REST 也能开房

**前端改动**:
- 新增 `src/api/room.ts`(房间 API), 扩展 `user.ts`(searchUser/requestFriend/getPendingRequests/acceptFriendRequest)
- 重写 `store/room.ts`(createRoom/joinRoom/refreshRoom/toggleReady/selectDept/leaveRoom 全走真实后端, 含轮询检测对方准备)
- 重写 `store/user.ts`(searchUsers/sendFriendRequest/loadPendingRequests/acceptPending)
- `FriendPanel.vue` 新增: 添加好友(搜索+请求) + 待处理申请列表(接受按钮) + 红点角标
- `GameHall/index.vue` 新增: 创建房间 / 加入房间(房号输入弹窗)入口
- `MatchMaking/index.vue` 重写: 邀请走真实后端, 选部门/准备走真实 API, 轮询房间状态自动进战斗

**端到端验证(playerA + playerB)**:
- 注册 → 搜索(playerA 找到 playerB, id=6) → 发送请求(status=0)
- playerB 查看待办 → 接受(status=1) → 双方成为好友
- playerA 创建房间(roomCode 216443) → playerB 用房号加入(playerCount:2)
- 房间详情显示 2 成员 → 选部门(sales) → 准备(readyStatus:1) ✅
- 离开房间 ✅
- `go build`/`go vet` 通过, Vite 无编译错误

### Bug 修复(联调实测发现) ✅
实测中发现并修复 3 个问题:

1. **房间状态残留导致卡死** (`service/room.go`)
   - 问题: 玩家创建房间后刷新页面/未调 leaveRoom, room_members 记录残留(left_at IS NULL),
     导致后续 createRoom/joinRoom 报「用户正在其它房间中」。
   - 修复: `requireOnlineAndIdle` 先自动清理该用户所有 left_at IS NULL 的残留记录, 再校验。

2. **邀请传错 id 报「双方不是好友」** (前端 Friend.id 语义错配)
   - 问题: 前端 `/api/user/friends` 返回的 `Friend.id` 是 friendship 记录 id(如 "3"),
     但 MatchMaking 邀请时 `Number(f.id)` 当 user id 传给 `/api/rooms/invites`,
     后端用错的 id 查好友关系 → 报「双方不是好友」。
   - 修复: adapter 的 `FriendClientResp` 新增 `userId` 字段(对端用户数字 id);
     前端 `Friend` 接口加 `userId`; MatchMaking 邀请改用 `friend.userId`。

3. **数据清理**: 清理了早期测试残留的房间成员记录, 让测试账号恢复可用。

修复后验证: frontend_user(真实好友 alice) → 创建房间 → 用 user id=1 邀请 alice → **成功**(status:0)。
连续创建两次房间(不离开)→ 第二次不报错(自动清理生效)。

### 在线状态修复 ✅
**问题**: 好友列表所有好友 `online` 写死为 `true`(adapter 占位值), 无法区分在线/离线。

**修复**:
- 后端 `AdapterHandler` 注入 `tokenSvc`; `getUserFriends` 改用 `tokenSvc.ResolveOnlineStatus(friendUID)`
  返回真实在线状态(基于 5 分钟内 token 心跳)。
- 前端 `FriendPanel` 增强: 展开时刷新好友列表 + 待办; 按"在线/离线"分组显示;
  绿点(在线, 带 glow)/灰点(离线) + "在线/离线"文字标签。

**验证**: frontend_user 在线时, 好友 alice 未登录 → `online:false`(灰色);
alice 登录并发请求后 → `online:true`(绿色)。✅

### 房间邀请通知修复 ✅
**问题**: 发送好友房间邀请后, 对方完全看不到通知(没有查询端点, 也没有 UI)。

**根因**: 邀请是 REST 写库(`room_invites`), 但缺「查询我收到的邀请」端点 + 前端展示。
另: 原 `AcceptInvite` 总是新建房间, 与「邀请加入房主已有房间」语义不符。

**修复**:
- 后端 `InviteFriend`: 邀请绑定邀请人**当前所在房间**(`findActiveRoom`); 房主须先建房再邀请
- 后端 `AcceptInvite`: 改为让被邀请方**加入 invite.RoomID 指向的房间**(不再新建)
- 后端新增 `GET /api/rooms/invites/received` + `ListReceivedInvites`(返回邀请人名+房号)
- 前端 `room.ts` 加 `getReceivedInvites`/`acceptRoomInvite`/`rejectRoomInvite`
- 前端 room store 加 `receivedInvites` 状态 + load/accept/reject
- 前端 MatchMaking 页: 左侧顶部显示「房间邀请」通知卡(邀请人+接受/拒绝按钮);
  轮询(2-3秒)拉取收到的邀请, 接受后自动同步房间并启动房间轮询

**验证**: frontend_user 建房 → 邀请 alice → **alice 查到邀请**(`fromUsername:frontend_user`)→
接受 → 房间详情显示两人(playerCount:2)。✅

## 七、后续工作(本次范围外)

1. **完整对局引擎**: 按 `Game_backend/游戏进行逻辑.md` + `Game_Rules_Adjusted-v2.md` 实现
   回合/出牌/BOSS结算/胜负/回放。`match_*` 表已就绪。
2. **前端联调**: `client.ts` 的 `USE_MOCK` 置 false; `socket.ts` 改原生 WS。
3. **成就/任务进度推进**: 当前只读; 需在对局结算时触发 progress 更新。
4. **生产化**: 限流、结构化日志落盘、SQLite 备份策略、(如需高并发)迁移回 Postgres/MySQL。

## 八、文件清单

```
cmd/server/main.go                    入口
config.yaml                           配置
internal/config/config.go             配置加载
internal/db/db.go                     SQLite + AutoMigrate
internal/model/{base,user,card,game_config,room,auth}.go   GORM 模型
internal/dto/dto.go                   请求/响应 DTO
internal/service/{token,auth,user,friend,room,content}.go  业务逻辑
internal/handler/{auth,user,friend,room,content,helpers}.go Gin 控制器
internal/middleware/auth.go           鉴权中间件
internal/realtime/{hub,conn,server,dispatch}.go  WebSocket 实时层
internal/router/router.go             路由
internal/server/server.go             HTTP+WS 装配
pkg/result/result.go                  响应封装
pkg/errs/errs.go                      错误码+业务异常
seed/seed.go                          静态数据
internal/service/service_test.go      业务测试
pkg/result/result_test.go             响应封装测试
README.md                             使用文档
docs/PROGRESS.md                      本文件
```
