import { StreamService } from '../../bindings/changeme/internal/stream'
import { parseFrame, type TlvFrame } from './protocol'

/**
 * 前后端通信客户端：一条 WebSocket 连接承载两个通道。
 *
 * - 数据面：二进制 TLV 帧（subscribe 订阅主题，接收大块数据）
 * - 信令面：JSON 文本帧（onEvent 监听事件；publish 发布事件，由后端转发）
 *
 * 主题订阅在两个通道间共享引用计数，同一主题既可收数据帧也可收事件。
 */

export type TlvFrameHandler = (frame: TlvFrame) => void

/** 收到的 JSON 事件 */
export interface BusEvent {
    topic: string
    event: string
    payload: unknown
}

export type EventHandler = (event: string, payload: unknown) => void

export class StreamClient {
    private frameHandlers = new Map<string, Set<TlvFrameHandler>>()
    private eventHandlers = new Map<string, Set<EventHandler>>()
    /** 主题引用计数：二进制订阅与事件监听共用 */
    private topicRefs = new Map<string, number>()

    private constructor(private ws: WebSocket) {
        ws.binaryType = 'arraybuffer'
        ws.onmessage = ev => {
            if (typeof ev.data === 'string') {
                this.dispatchEvent(ev.data)
            } else {
                this.dispatchFrame(ev.data as ArrayBuffer)
            }
        }
    }

    /** 连接到 Go 端推流服务（地址来自 StreamService bindings）。 */
    static async connect(): Promise<StreamClient> {
        const url = await StreamService.URL()
        const ws = await new Promise<WebSocket>((resolve, reject) => {
            const socket = new WebSocket(url)
            socket.onopen = () => resolve(socket)
            socket.onerror = () => reject(new Error(`WebSocket 连接失败: ${url}`))
        })
        return new StreamClient(ws)
    }

    /** 订阅主题的二进制数据帧，返回取消订阅函数。 */
    subscribe(topic: string, handler: TlvFrameHandler): () => void {
        let set = this.frameHandlers.get(topic)
        if (!set) {
            set = new Set()
            this.frameHandlers.set(topic, set)
            this.acquireTopic(topic)
        }
        set.add(handler)
        return () => {
            set!.delete(handler)
            if (set!.size === 0) {
                this.frameHandlers.delete(topic)
                this.releaseTopic(topic)
            }
        }
    }

    /** 监听主题上的 JSON 事件，返回取消监听函数。 */
    onEvent(topic: string, handler: EventHandler): () => void {
        let set = this.eventHandlers.get(topic)
        if (!set) {
            set = new Set()
            this.eventHandlers.set(topic, set)
            this.acquireTopic(topic)
        }
        set.add(handler)
        return () => {
            set!.delete(handler)
            if (set!.size === 0) {
                this.eventHandlers.delete(topic)
                this.releaseTopic(topic)
            }
        }
    }

    /** 发布事件：发送给后端，由后端转发给该主题的其他订阅者（不含自己）。 */
    publish(topic: string, event: string, payload?: unknown) {
        if (this.ws.readyState !== WebSocket.OPEN) return
        this.ws.send(JSON.stringify({ action: 'publish', topic, event, payload: payload ?? null }))
    }

    close() {
        this.ws.close()
        this.frameHandlers.clear()
        this.eventHandlers.clear()
        this.topicRefs.clear()
    }

    /* ---------- 内部分发 ---------- */

    private dispatchFrame(buffer: ArrayBuffer) {
        const frame = parseFrame(buffer)
        if (!frame) return
        this.frameHandlers.get(frame.topic)?.forEach(h => h(frame))
    }

    private dispatchEvent(text: string) {
        try {
            const msg = JSON.parse(text) as BusEvent
            this.eventHandlers.get(msg.topic)?.forEach(h => h(msg.event, msg.payload))
        } catch {
            // 非 JSON 文本帧，忽略
        }
    }

    /* ---------- 主题引用计数 ---------- */

    private acquireTopic(topic: string) {
        const count = (this.topicRefs.get(topic) ?? 0) + 1
        this.topicRefs.set(topic, count)
        if (count === 1) this.sendControl('subscribe', [topic])
    }

    private releaseTopic(topic: string) {
        const count = (this.topicRefs.get(topic) ?? 0) - 1
        if (count <= 0) {
            this.topicRefs.delete(topic)
            this.sendControl('unsubscribe', [topic])
        } else {
            this.topicRefs.set(topic, count)
        }
    }

    private sendControl(action: 'subscribe' | 'unsubscribe', topics: string[]) {
        if (this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({ action, topics }))
        }
    }
}
