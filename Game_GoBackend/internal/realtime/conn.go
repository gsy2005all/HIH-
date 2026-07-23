package realtime

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

// connection 抽象底层 WebSocket 连接, 便于测试/替换。
type connection interface {
	ReadMessage() (messageType int, p []byte, err error)
	WriteMessage(messageType int, data []byte) error
	SetReadDeadline(t time.Time) error
	SetWriteDeadline(t time.Time) error
	Close() error
}

// wsConn 基于 gorilla/websocket 的实现。
type wsConn struct {
	c *websocket.Conn
}

func (w *wsConn) ReadMessage() (int, []byte, error)     { return w.c.ReadMessage() }
func (w *wsConn) WriteMessage(t int, data []byte) error { return w.c.WriteMessage(t, data) }
func (w *wsConn) SetReadDeadline(t time.Time) error     { return w.c.SetReadDeadline(t) }
func (w *wsConn) SetWriteDeadline(t time.Time) error    { return w.c.SetWriteDeadline(t) }
func (w *wsConn) Close() error                          { return w.c.Close() }

// Envelope 统一 JSON 消息信封。前端/后端共用此结构。
// 收发都是 { "event": "...", "data": {...} }。
type Envelope struct {
	Event string          `json:"event"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// newEnvelope 构造一条事件消息(JSON 字节)。
func newEnvelope(event string, payload any) ([]byte, error) {
	if payload == nil {
		return json.Marshal(Envelope{Event: event})
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Envelope{Event: event, Data: raw})
}
