package realtime

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shturl/wa-gobackend/internal/service"
)

const (
	// 心跳与超时配置
	pongWait       = 60 * time.Second
	pingPeriod     = 50 * time.Second
	writeWait      = 10 * time.Second
	sendBufferSize = 64
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	// 允许所有来源(开发环境); 生产应限制。
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Server 封装 WebSocket 实时服务。
type Server struct {
	hub *Hub
}

// New 创建 server (hub 持有 tokenSvc 用于鉴权)。
func New(tokenSvc *service.TokenService) *Server {
	return &Server{hub: NewHub(tokenSvc)}
}

// Hub 暴露 hub 供 HTTP 层调用推送。
func (s *Server) Hub() *Hub { return s.hub }

// ServeHTTP 处理 WebSocket 升级请求 (挂载到 /ws)。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 鉴权: 从 query 取 token (?token=xxx)
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}
	userID, err := s.hub.tokenSvc.ResolveUserID(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Warn("ws upgrade failed", "err", err, "userId", userID)
		return
	}

	client := &Client{
		UserID: userID,
		Rooms:  make(map[string]struct{}),
		conn:   &wsConn{c: ws},
		hub:    s.hub,
		send:   make(chan []byte, sendBufferSize),
	}
	s.hub.Register(client)
	go s.hub.tokenSvc.MarkOnline(userID)

	log.Info("ws connected", "userId", userID, "remote", ws.RemoteAddr())

	// 写循环
	go s.writePump(client)
	// 读循环(阻塞, 返回时关闭)
	s.readPump(client)
}

// readPump 读取客户端消息并分发。
func (s *Server) readPump(c *Client) {
	defer func() {
		c.close()
		s.hub.Unregister(c)
		log.Info("ws disconnected", "userId", c.UserID)
	}()

	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Warn("ws read error", "userId", c.UserID, "err", err)
			}
			return
		}
		// 重置读超时(收到任意消息视为活跃)
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		s.dispatch(c, message)
	}
}

// writePump 把 send channel 中的消息写到 WebSocket。
func (s *Server) writePump(c *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// close 安全关闭客户端连接(幂等)。
func (c *Client) close() {
	if c == nil || c.conn == nil {
		return
	}
	// 关闭 send channel, 触发 writePump 退出; 直接关连接避免重复
	defer func() { _ = recover() }()
	_ = c.conn.Close()
}
