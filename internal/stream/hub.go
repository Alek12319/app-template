// Package stream 实现本地 WebSocket 推流：TLV 二进制帧（数据面）与 JSON 事件（信令面）
// 共用一条连接。Hub 负责连接与主题订阅，FrameBuilder 负责 TLV 编码，
// StreamService / EventService 是暴露给前端的 bindings 入口。
package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// 控制消息（文本帧，JSON）。订阅/退订与前端发布事件共用此结构。
type controlMessage struct {
	Action  string          `json:"action"`  // subscribe / unsubscribe / publish
	Topics  []string        `json:"topics"` // subscribe / unsubscribe 用
	Topic   string          `json:"topic"`  // publish 用
	Event   string          `json:"event"`  // publish 用
	Payload json.RawMessage `json:"payload"` // publish 用
}

// eventMessage 事件消息（文本帧，JSON），后端广播给订阅者。
type eventMessage struct {
	Topic   string          `json:"topic"`
	Event   string          `json:"event"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// client 一个已升级的 WebSocket 连接及其订阅的主题。
type client struct {
	conn   *websocket.Conn
	topics map[string]struct{}
	wmu    sync.Mutex // 串行化同一连接上的写操作
}

// Hub 管理 WebSocket 连接，按主题分发 TLV 帧。
type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	url     string
}

// NewHub 创建 Hub。
func NewHub() *Hub {
	return &Hub{clients: make(map[*client]struct{})}
}

// Start 在 127.0.0.1 随机端口启动 WebSocket 服务，返回 ws 地址。
func (h *Hub) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/stream", h.handle)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("stream: 监听本地端口失败: %w", err)
	}

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("stream: ws 服务退出: %v", err)
		}
	}()

	h.url = "ws://" + ln.Addr().String() + "/stream"
	return nil
}

// URL 返回前端连接用的 ws 地址。
func (h *Hub) URL() string {
	return h.url
}

// handle 升级连接并进入控制消息读取循环。
func (h *Hub) handle(w http.ResponseWriter, r *http.Request) {
	// 仅监听本地回环，跳过 Origin 校验（WebView 的 Origin 是 wails.localhost 等自定义域）
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	conn.SetReadLimit(64 * 1024) // 控制消息很小，限制读取上限

	c := &client{conn: conn, topics: make(map[string]struct{})}

	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		conn.Close(websocket.StatusNormalClosure, "bye")
	}()

	ctx := r.Context()
	for {
		typ, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			continue // 客户端目前不发送二进制帧
		}

		var msg controlMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		// 与 Publish 中的读取使用同一把锁，避免数据竞争
		switch msg.Action {
		case "subscribe", "unsubscribe":
			h.mu.Lock()
			c.topics = applyTopics(c.topics, msg.Action, msg.Topics)
			h.mu.Unlock()
		case "publish":
			// 前端发布事件：转发给订阅了该主题的其他连接（不含发送者）
			data, err := json.Marshal(eventMessage{Topic: msg.Topic, Event: msg.Event, Payload: msg.Payload})
			if err == nil {
				h.publishText(msg.Topic, data, c)
			}
		}
	}
}

// applyTopics 根据控制消息更新订阅表（纯函数，便于测试）。
func applyTopics(topics map[string]struct{}, action string, changed []string) map[string]struct{} {
	next := make(map[string]struct{}, len(topics)+len(changed))
	for t := range topics {
		next[t] = struct{}{}
	}
	switch action {
	case "subscribe":
		for _, t := range changed {
			next[t] = struct{}{}
		}
	case "unsubscribe":
		for _, t := range changed {
			delete(next, t)
		}
	}
	return next
}

// Publish 向订阅了 topic 的所有连接发送一帧二进制数据，返回送达的连接数。
func (h *Hub) Publish(topic string, frame []byte) int {
	return h.writeToTopic(topic, websocket.MessageBinary, frame, nil)
}

// PublishEvent 向订阅了 topic 的所有连接广播一条 JSON 事件（后端主动通知），返回送达数。
func (h *Hub) PublishEvent(topic, event string, payload any) int {
	msg := eventMessage{Topic: topic, Event: event}
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0
		}
		msg.Payload = raw
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return 0
	}
	return h.publishText(topic, data, nil)
}

// publishText 向订阅者发送文本帧（except 非 nil 时排除该连接）。
func (h *Hub) publishText(topic string, data []byte, except *client) int {
	return h.writeToTopic(topic, websocket.MessageText, data, except)
}

// writeToTopic 收集订阅者并在锁外写入，返回成功写入的连接数。
func (h *Hub) writeToTopic(topic string, typ websocket.MessageType, data []byte, except *client) int {
	// 先在读锁内收集目标连接，写操作在锁外进行
	h.mu.RLock()
	targets := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		if c == except {
			continue
		}
		if _, ok := c.topics[topic]; ok {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	delivered := 0
	for _, c := range targets {
		c.wmu.Lock()
		err := c.conn.Write(ctx, typ, data)
		c.wmu.Unlock()
		if err == nil {
			delivered++
		}
	}
	return delivered
}

// ClientCount 返回当前连接数。
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
