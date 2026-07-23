# 枭塔外贸远征 — 全栈卡牌对战游戏

双人合作卡牌对战游戏。前端 Vue3 + Electron，后端 Go(Gin + GORM + SQLite)。

## 项目结构

```
test-git/
├── Game_Frontend/      # 前端 (Vue3 + TypeScript + Vite + Electron)
│   └── src/
│       ├── api/        # API 请求层 (对接后端)
│       ├── views/      # 页面 (登录/大厅/匹配/战斗/结算/排行榜等)
│       ├── components/ # 组件 (好友面板/卡牌/倒计时等)
│       ├── store/      # Pinia 状态管理 (user/room)
│       └── utils/      # 工具 (卡牌数据/WebSocket/游戏计算)
│
└── Game_GoBackend/     # 后端 (Go + Gin + GORM + SQLite)
    ├── cmd/server/     # 入口
    ├── config.yaml     # 配置
    └── internal/
        ├── model/      # GORM 模型 (22 张表)
        ├── service/    # 业务逻辑 (auth/user/friend/room/token)
        ├── handler/    # HTTP 控制器 + 前端适配层
        ├── realtime/   # WebSocket 实时房间层
        ├── middleware/ # 鉴权中间件
        └── router/     # 路由
```

## 技术栈

| 层 | 技术 |
|---|---|
| 前端框架 | Vue 3.5 + Vite + TypeScript |
| 桌面打包 | Electron |
| UI | Element Plus |
| 游戏渲染 | PixiJS + GSAP |
| 后端框架 | Go + Gin |
| ORM | GORM |
| 数据库 | SQLite (纯 Go 驱动, 无需 CGO) |
| 实时通信 | WebSocket (gorilla/websocket) |
| 认证 | BCrypt + 不透明 Token |

## 快速开始

### 后端

```bash
cd Game_GoBackend
go env -w GOPROXY=https://goproxy.cn,direct
go env -w GOSUMDB=off
go run ./cmd/server          # 端口 8080
```

### 前端

```bash
cd Game_Frontend
npm install
npm run dev                  # 端口 5173
```

浏览器打开 http://localhost:5173/

详细文档见 [`Game_GoBackend/docs/PROGRESS.md`](Game_GoBackend/docs/PROGRESS.md)。
