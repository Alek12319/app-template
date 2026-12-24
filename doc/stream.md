# 二进制推流协议（TLV over WebSocket）

本模板的前后端通信模块（`stream` 包 + 前端 `transport/`），一条本地 WebSocket 连接承载两个通道：

- **数据面**：Go 端持续推送 TLV 二进制帧，前端订阅主题后接收、零拷贝解析。适用于波形、遥测、图像等大数据量、高频推送
- **信令面**：JSON 事件走同一条连接的文本帧，后端可主动广播，前端按 `topic + event` 监听

小数据与请求响应仍走 bindings。

架构一览：

```
控制面（JSON）：bindings（StoreService / StreamService.StartDemo 等）
数据面（二进制）：ws://127.0.0.1:<随机端口>/stream  ← TLV 帧
```

## 一、为什么要二进制通道

| 对比项 | bindings（JSON） | TLV over WS |
|---|---|---|
| 单帧体积（1024 × float32） | 约 18 KB（数字文本） | 约 4 KB（紧凑二进制） |
| 解析成本 | JSON 全量解析 + 数字转换 | 按偏移直接读，数组零拷贝视图化 |
| 通信模式 | 请求-响应 | 服务端主动推送，长连接复用 |

应用内"推流演示"页（`/stream`）可实时对比这两项指标。

## 二、帧格式（开放格式，小端字节序）

```
帧头（8 字节）
┌───────┬─────────┬───────┬────────────┐
│ magic │ version │ flags │ payloadLen │
│ 2B    │ 1B      │ 1B    │ 4B (uint32)│
│ "TL"  │ =1      │ =0    │            │
└───────┴─────────┴───────┴────────────┘

TLV 条目（连续排列直到 payload 结束）
┌──────┬───────┬──────┬─────────┬────────────┐
│ tag  │ flags │ len  │ padding │ value      │
│ 2B   │ 1B    │ 4B   │ 0~3B    │ len 字节   │
│uint16│       │uint32│（可选） │            │
└──────┴───────┴──────┴─────────┴────────────┘
```

**对齐规则**：`flags` 第 0 位为 1 时，`value` 起始偏移（相对帧首）已按 4 字节对齐，中间用 0 填充。这是给大块同类型数组准备的：前端可直接 `new Float32Array(buffer, offset, count)` 建立视图，**不发生任何拷贝**；不对齐的紧凑条目则由 `DataView` 按偏移读取。

**主题路由**：`tag = 0` 固定保留为 UTF-8 字符串，表示该帧所属主题。一条连接可以订阅多个主题，帧内自带主题名即可正确分发。

## 三、Tag 约定（前后端共享契约）

Go 端定义在 [internal/stream/frame.go](../internal/stream/frame.go)，TS 端定义在 [useTlvStream.ts](../frontend/src/composables/useTlvStream.ts)，**两端必须保持一致**：

| tag | 类型 | 含义 |
|---|---|---|
| 0 | string | 主题名（保留） |
| 1 | uint64 | 纳秒时间戳 |
| 2 | uint32 | 帧序号 |
| 3 | float32[] | 波形采样（4 字节对齐，零拷贝） |

新增数据字段时：Go 端加常量 + `FrameBuilder.Add*` 调用，TS 端在 `TAGS` 加同名常量并用 `readFloat32Array / readUint32 / readUint64` 读取。

## 四、控制与事件消息（JSON 文本帧）

订阅/退订通过 WebSocket 文本帧发送：

```json
{ "action": "subscribe", "topics": ["wave"] }
{ "action": "unsubscribe", "topics": ["wave"] }
```

前端不需要手写这些消息，`StreamClient.subscribe / onEvent` 会自动发送（两个通道共享主题引用计数）。

### 事件总线

事件消息同样走文本帧，后端主动推送给订阅者：

```json
{ "topic": "app", "event": "demo-started", "payload": { "topic": "wave", "fps": 30 } }
```

三条使用路径：

| 方向 | 用法 |
|---|---|
| Go → 前端 | 任意 Go 代码调用 `hub.PublishEvent(topic, event, payload)`（如推流启停通知） |
| 前端请求后端广播 | bindings `EventService.Emit(topic, event, payload)`，后端转发给所有订阅者 |
| 前端 → 其他窗口 | `publishEvent(topic, event, payload)`，经后端转发，不含发送者自身 |

前端监听：

```ts
import { onEvent } from '../transport'

const off = await onEvent('app', 'demo-started', payload => {
    // payload 已是解析后的对象
})
// 组件卸载时
off()
```

## 五、代码地图

| 文件 | 职责 |
|---|---|
| [internal/stream/frame.go](../internal/stream/frame.go) | 帧格式常量、`FrameBuilder` 编码器（Add/AddAligned/AddFloat32s…） |
| [internal/stream/hub.go](../internal/stream/hub.go) | WS Hub：连接管理、主题订阅、`Publish` 分发二进制帧、`PublishEvent` 广播 JSON 事件 |
| [internal/stream/service.go](../internal/stream/service.go) | bindings 服务：`URL()` 给前端连接地址；演示数据源 30fps 推送；启停时广播事件 |
| [internal/stream/event.go](../internal/stream/event.go) | bindings 服务：`Emit()` 前端请求后端广播事件 |
| [frontend/src/transport/](../frontend/src/transport/) | 前端通信模块：`protocol`（TLV 解析）、`client`（一条连接双通道）、`bus`（共享连接 + `onEvent/publishEvent`） |
| [StreamView.vue](../frontend/src/views/StreamView.vue) | 演示页：canvas 波形 + 实时统计 + 事件日志 + TLV/JSON 对照 |

## 六、接入自己的数据源

1. 定义业务 tag 常量（Go + TS 两端同步）
2. 数据生产处构造帧并发布：

```go
b := stream.NewFrameBuilder()
b.AddString(stream.TagTopic, "my-topic")
b.AddUint64(stream.TagTimestamp, uint64(time.Now().UnixNano()))
b.AddFloat32s(100, samples) // 自定义 tag 100
s.hub.Publish("my-topic", b.Build())
```

3. 前端订阅：

```ts
import { getStream, readFloat32Array } from '../transport'

const client = await getStream() // 共享连接，组件只管订阅
const off = client.subscribe('my-topic', frame => {
    const samples = readFloat32Array(frame, 100) // 对齐条目零拷贝
    // 直接用于渲染 / 计算
})
// 组件卸载时
off()
```

## 七、单元测试

帧编解码有往返测试（含对齐断言）：

```bash
go test ./stream
```
