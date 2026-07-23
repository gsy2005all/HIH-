// Package realtime 实现实时房间层。
//
// 实现说明: 原计划使用 zishang520/socket.io(Go 版 Socket.IO v5 服务端) 以兼容前端
// socket.io-client。但该库依赖 webtransport-go -> quic-go 的版本耦合在 Windows 上
// 无法稳定编译(quic-go v0.59 改了 ConnectionTracingID/http3.Conn API, 降级又与 qpack
// 冲突)。考虑到前端 socket.ts 目前是"已定义但未被任何页面 import"的脚手架,
// 改用原生 WebSocket + JSON 信封是最务实的方案(对齐本计划"风险与取舍"中的备选)。
//
// 前端需将 socket.ts 从 socket.io-client 改为原生 WebSocket(见 README "前端切换" 章节)。
// 事件名与前端 socket.ts 定义的常量保持一致。
package realtime

import (
	"sync"

	"github.com/shturl/wa-gobackend/internal/service"
	"golang.org/x/exp/slog"
)

// 事件名常量, 与前端 socket.ts 一一对应。
const (
	EvRoomCreate      = "room:create"
	EvRoomJoin        = "room:join"
	EvRoomPlayerJoin  = "room:playerJoin"
	EvRoomPlayerLeave = "room:playerLeave"

	EvMatchInvite    = "match:invite"
	EvMatchInvited   = "match:invited"
	EvMatchAccept    = "match:accept"
	EvMatchDecline   = "match:decline"
	EvMatchCancelled = "match:cancelled"
	EvMatchMatched   = "match:matched"

	EvGamePlayCard     = "game:playCard"
	EvGameShopBuy      = "game:shopBuy"
	EvGameBossAction   = "game:bossAction"
	EvGameShieldChange = "game:shieldChange"
	EvGameSyncState    = "game:syncState"

	EvResultGameOver   = "result:gameOver"
	EvResultReplayData = "result:replayData"
)

var log = slog.With("component", "realtime")

// Client 表示一个已连接的 WebSocket 客户端。
type Client struct {
	UserID int64
	Rooms  map[string]struct{} // 该客户端加入的房间
	conn   connection
	hub    *Hub
	send   chan []byte
}

// Hub 维护 userId -> client 的在线映射 + 房间 -> clients 映射, 用于事件路由。
type Hub struct {
	mu       sync.RWMutex
	clients  map[int64]*Client            // userId -> client
	rooms    map[string]map[int64]*Client // roomCode -> userId -> client
	tokenSvc *service.TokenService
}

// NewHub 创建 hub。
func NewHub(tokenSvc *service.TokenService) *Hub {
	return &Hub{
		clients:  make(map[int64]*Client),
		rooms:    make(map[string]map[int64]*Client),
		tokenSvc: tokenSvc,
	}
}

// Register 标记用户上线, 返回是否替换了旧连接。
func (h *Hub) Register(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if old, ok := h.clients[c.UserID]; ok && old != c {
		// 旧连接踢下线
		go old.close()
	}
	h.clients[c.UserID] = c
}

// Unregister 标记用户离线(从所有房间移除)。
func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if cur, ok := h.clients[c.UserID]; ok && cur == c {
		delete(h.clients, c.UserID)
	}
	for room := range c.Rooms {
		if members, ok := h.rooms[room]; ok {
			delete(members, c.UserID)
			if len(members) == 0 {
				delete(h.rooms, room)
			}
		}
	}
}

// JoinRoom 加入房间。
func (h *Hub) JoinRoom(roomCode string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[roomCode] == nil {
		h.rooms[roomCode] = make(map[int64]*Client)
	}
	h.rooms[roomCode][c.UserID] = c
	c.Rooms[roomCode] = struct{}{}
}

// LeaveRoom 离开房间。
func (h *Hub) LeaveRoom(roomCode string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if members, ok := h.rooms[roomCode]; ok {
		delete(members, c.UserID)
		if len(members) == 0 {
			delete(h.rooms, roomCode)
		}
	}
	delete(c.Rooms, roomCode)
}

// EmitTo 向指定用户推送事件。
func (h *Hub) EmitTo(userID int64, event string, payload any) bool {
	h.mu.RLock()
	c, ok := h.clients[userID]
	h.mu.RUnlock()
	if !ok {
		return false
	}
	msg, err := newEnvelope(event, payload)
	if err != nil {
		return false
	}
	select {
	case c.send <- msg:
	default:
		// send buffer 满, 视为慢消费者, 关闭连接
		go c.close()
	}
	return true
}

// EmitToRoom 向房间内(可选排除某用户)广播。
func (h *Hub) EmitToRoom(roomCode, event string, payload any, excludeUserID int64) {
	h.mu.RLock()
	members := h.rooms[roomCode]
	if members == nil {
		h.mu.RUnlock()
		return
	}
	targets := make([]*Client, 0, len(members))
	for _, c := range members {
		if excludeUserID != 0 && c.UserID == excludeUserID {
			continue
		}
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	msg, err := newEnvelope(event, payload)
	if err != nil {
		return
	}
	for _, c := range targets {
		select {
		case c.send <- msg:
		default:
			go c.close()
		}
	}
}

// IsOnline 用户是否在线。
func (h *Hub) IsOnline(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

// OnlineUserIDs 当前在线用户 id 快照。
func (h *Hub) OnlineUserIDs() []int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]int64, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}
