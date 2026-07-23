package realtime

import (
	"encoding/json"
	"math/rand"
	"time"
)

// dispatch 解析客户端发来的 Envelope 并路由到对应事件处理。
func (s *Server) dispatch(c *Client, message []byte) {
	var env Envelope
	if err := json.Unmarshal(message, &env); err != nil {
		s.sendError(c, "invalid message format")
		return
	}
	switch env.Event {
	// ===== Room =====
	case EvRoomCreate:
		s.handleRoomCreate(c)
	case EvRoomJoin:
		var p struct {
			RoomCode string `json:"roomCode"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleRoomJoin(c, p.RoomCode)
	case EvRoomPlayerLeave:
		var p struct {
			RoomCode string `json:"roomCode"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleRoomLeave(c, p.RoomCode)
	// ===== Match =====
	case EvMatchInvite:
		var p struct {
			FriendID int64 `json:"friendId"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleMatchInvite(c, p.FriendID)
	case EvMatchAccept:
		var p struct {
			FromUserID int64 `json:"fromUserId"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleMatchAccept(c, p.FromUserID)
	case EvMatchDecline:
		var p struct {
			FromUserID int64 `json:"fromUserId"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleMatchDecline(c, p.FromUserID)
	case EvMatchCancelled:
		var p struct {
			ToUserID int64 `json:"toUserId"`
		}
		_ = json.Unmarshal(env.Data, &p)
		s.handleMatchCancelled(c, p.ToUserID)
	// ===== Game (脚手架: 广播给房间) =====
	case EvGamePlayCard, EvGameShopBuy, EvGameBossAction, EvGameShieldChange, EvGameSyncState:
		s.handleGameBroadcast(c, env.Event, env.Data)
	// ===== Result (脚手架) =====
	case EvResultGameOver:
		s.handleGameBroadcast(c, env.Event, env.Data)
	case EvResultReplayData:
		s.send(c, EvResultReplayData, map[string]any{"ok": true, "data": json.RawMessage(env.Data)})
	default:
		s.sendError(c, "unknown event: "+env.Event)
	}
}

// ===== Room handlers =====

func (s *Server) handleRoomCreate(c *Client) {
	roomCode := makeRoomCode(c.UserID)
	s.hub.JoinRoom(roomCode, c)
	s.send(c, EvRoomCreate, map[string]any{
		"roomCode": roomCode,
		"host":     c.UserID,
	})
}

func (s *Server) handleRoomJoin(c *Client, roomCode string) {
	if roomCode == "" {
		s.sendError(c, "missing roomCode")
		return
	}
	s.hub.JoinRoom(roomCode, c)
	// 广播给房间内其它成员
	s.hub.EmitToRoom(roomCode, EvRoomPlayerJoin, map[string]any{
		"userId":   c.UserID,
		"roomCode": roomCode,
	}, c.UserID)
	s.send(c, EvRoomJoin, map[string]any{"ok": true, "roomCode": roomCode})
}

func (s *Server) handleRoomLeave(c *Client, roomCode string) {
	if roomCode == "" {
		return
	}
	s.hub.LeaveRoom(roomCode, c)
	s.hub.EmitToRoom(roomCode, EvRoomPlayerLeave, map[string]any{
		"userId":   c.UserID,
		"roomCode": roomCode,
	}, 0)
}

// ===== Match handlers =====

func (s *Server) handleMatchInvite(c *Client, friendID int64) {
	if friendID == 0 {
		s.sendError(c, "missing friendId")
		return
	}
	delivered := s.hub.EmitTo(friendID, EvMatchInvited, map[string]any{
		"fromUserId": c.UserID,
		"toUserId":   friendID,
	})
	s.send(c, EvMatchInvite, map[string]any{
		"ok":        delivered,
		"toUserId":  friendID,
		"delivered": delivered,
	})
}

func (s *Server) handleMatchAccept(c *Client, fromUserID int64) {
	roomCode := makeRoomCode(fromUserID)
	payload := map[string]any{
		"roomCode": roomCode,
		"player1":  fromUserID,
		"player2":  c.UserID,
	}
	s.hub.EmitTo(fromUserID, EvMatchMatched, payload)
	s.send(c, EvMatchMatched, payload)
}

func (s *Server) handleMatchDecline(c *Client, fromUserID int64) {
	s.hub.EmitTo(fromUserID, EvMatchDecline, map[string]any{
		"fromUserId": fromUserID,
		"byUserId":   c.UserID,
	})
}

func (s *Server) handleMatchCancelled(c *Client, toUserID int64) {
	s.hub.EmitTo(toUserID, EvMatchCancelled, map[string]any{
		"byUserId": c.UserID,
	})
}

// ===== Game / Result handlers =====

// handleGameBroadcast 把游戏事件广播给客户端所在的所有房间(排除自己)。
func (s *Server) handleGameBroadcast(c *Client, event string, data json.RawMessage) {
	payload := map[string]any{
		"userId": c.UserID,
	}
	// 把原始 data 解回 map 合并(若可解析)
	var extra map[string]any
	if err := json.Unmarshal(data, &extra); err == nil {
		for k, v := range extra {
			payload[k] = v
		}
	} else {
		payload["data"] = json.RawMessage(data)
	}
	// 广播给该客户端所在的每个房间
	for roomCode := range c.Rooms {
		s.hub.EmitToRoom(roomCode, event, payload, c.UserID)
	}
}

// ===== helpers =====

func (s *Server) send(c *Client, event string, payload any) {
	msg, err := newEnvelope(event, payload)
	if err != nil {
		return
	}
	select {
	case c.send <- msg:
	default:
		go c.close()
	}
}

func (s *Server) sendError(c *Client, message string) {
	s.send(c, "error", map[string]any{"message": message})
}

// makeRoomCode 生成基于用户 id 的伪唯一房间号。
func makeRoomCode(userID int64) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano() + userID))
	code := r.Intn(900000) + 100000 // 100000..999999
	return itoa(code)
}

// itoa 轻量 int->string, 避免 strconv 依赖(减少导入)。
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := [20]byte{}
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[pos:])
}
