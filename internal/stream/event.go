package stream

// EventService JSON 事件总线入口（通过 Wails bindings 暴露）。
//
// 事件走 WebSocket 文本帧（与 TLV 二进制数据共用一条连接，按 topic 分发）：
//   - 后端主动通知：Go 代码直接调用 hub.PublishEvent
//   - 前端发起广播：调用本服务 Emit，由后端转发给所有订阅者（含其他窗口）
type EventService struct {
	hub *Hub
}

// NewEventService 创建事件服务，与推流服务共享同一个 Hub。
func NewEventService(hub *Hub) *EventService {
	return &EventService{hub: hub}
}

// Emit 向 topic 的所有订阅者广播一条事件，返回送达的连接数。
//
// payload 可为 nil 或任意可 JSON 序列化的数据。
func (s *EventService) Emit(topic, event string, payload any) int {
	return s.hub.PublishEvent(topic, event, payload)
}
