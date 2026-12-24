package stream

import (
	"math"
	"sync"
	"time"
)

// 演示推流参数
const (
	demoTopic   = "wave"
	demoSamples = 1024
	demoFPS     = 30
)

// StreamService 为前端提供 WebSocket 推流入口与演示数据源（通过 Wails bindings 暴露）。
//
// 数据面：前端用 URL() 拿到地址后建立 WebSocket，订阅主题，接收 TLV 二进制帧。
// 控制面：StartDemo / StopDemo 控制演示数据源；GetDemoWaveJSON 用于与 JSON 序列化做性能对照。
type StreamService struct {
	hub *Hub

	mu         sync.Mutex
	stop       chan struct{}
	running    bool
	frameIndex uint32
	phase      float64
	samples    []float32
}

// NewService 创建推流服务并启动本地 WebSocket 服务。
func NewService() (*StreamService, error) {
	hub := NewHub()
	if err := hub.Start(); err != nil {
		return nil, err
	}
	return &StreamService{
		hub:     hub,
		samples: make([]float32, demoSamples),
	}, nil
}

// URL 返回 WebSocket 推流地址（ws://127.0.0.1:随机端口/stream）。
func (s *StreamService) URL() string {
	return s.hub.URL()
}

// Hub 返回底层 Hub，供 EventService 等共享同一条连接通道。
func (s *StreamService) Hub() *Hub {
	return s.hub
}

// IsDemoRunning 返回演示推流是否正在进行。
func (s *StreamService) IsDemoRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// StartDemo 启动演示推流：以 30fps 向 "wave" 主题推送 1024 点正弦波。
func (s *StreamService) StartDemo() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.stop = make(chan struct{})
	stop := s.stop
	s.mu.Unlock()

	// 后端主动通知：广播推流已启动事件
	s.hub.PublishEvent("app", "demo-started", map[string]any{
		"topic": demoTopic,
		"fps":   demoFPS,
	})

	go s.demoLoop(stop)
}

// StopDemo 停止演示推流。
func (s *StreamService) StopDemo() {
	s.mu.Lock()
	if s.running {
		close(s.stop)
		s.running = false
		s.hub.PublishEvent("app", "demo-stopped", nil)
	}
	s.mu.Unlock()
}

// demoLoop 推流主循环：生成波形、编码 TLV 帧、按主题发布。
func (s *StreamService) demoLoop(stop chan struct{}) {
	ticker := time.NewTicker(time.Second / demoFPS)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.mu.Lock()
			s.phase += 0.035
			s.frameIndex++
			s.fillWaveLocked()
			frame := s.buildFrameLocked()
			s.mu.Unlock()

			s.hub.Publish(demoTopic, frame)
		}
	}
}

// fillWaveLocked 生成正弦叠加波形（需要持有 s.mu）。
func (s *StreamService) fillWaveLocked() {
	for i := range s.samples {
		x := float64(i) * 0.02
		s.samples[i] = float32(
			math.Sin(x+s.phase)*0.6 +
				math.Sin(x*3.1+s.phase*1.7)*0.25 +
				math.Sin(x*7.3-s.phase*0.6)*0.1,
		)
	}
}

// buildFrameLocked 编码一帧数据（需要持有 s.mu）。
func (s *StreamService) buildFrameLocked() []byte {
	b := NewFrameBuilder()
	b.AddString(TagTopic, demoTopic)
	b.AddUint64(TagTimestamp, uint64(time.Now().UnixNano()))
	b.AddUint32(TagFrameIndex, s.frameIndex)
	b.AddFloat32s(TagSamples, s.samples)
	return b.Build()
}

// GetDemoWaveJSON 返回当前波形采样数组。
// 与 TLV 通道对照用：bindings 会把结果做 JSON 序列化（数字数组），前端可对比两者的耗时与体积。
func (s *StreamService) GetDemoWaveJSON() []float32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]float32, len(s.samples))
	copy(out, s.samples)
	return out
}

// GetDemoFrameBytes 返回最近一帧的 TLV 字节数，供前端展示单帧体积。
func (s *StreamService) GetDemoFrameBytes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buildFrameLocked())
}
