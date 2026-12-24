/**
 * TLV 二进制帧协议：解析器与类型化读取。
 *
 * 帧格式与 Go 端 stream/frame.go 一致（小端）：
 *   帧头 8B：magic(2B "TL") + version(1B) + flags(1B) + payloadLen(4B)
 *   条目：  tag(2B) + flags(1B) + len(4B) + [padding] + value
 * flags 第 0 位 = value 起始已 4 字节对齐，可直接用 TypedArray 视图化。
 */

/* ---------- 协议常量（与 Go 端保持一致） ---------- */

export const TLV_HEADER_SIZE = 8
export const TLV_ENTRY_HEADER_SIZE = 7
export const TLV_FLAG_ALIGNED4 = 0x01

/** 业务 tag 约定（与 Go 端 stream/frame.go 保持一致） */
export const TAGS = {
    topic: 0,      // string，主题名
    timestamp: 1,  // uint64，纳秒时间戳
    frameIndex: 2, // uint32，帧序号
    samples: 3,    // float32[]，波形采样
} as const

/* ---------- 帧解析 ---------- */

/** 单个 TLV 条目在帧内的定位信息 */
export interface TlvEntry {
    tag: number
    /** value 起始偏移（相对帧首） */
    offset: number
    /** value 字节长度 */
    length: number
    /** 是否已 4 字节对齐（可零拷贝视图化） */
    aligned: boolean
}

/** 解析后的一帧 */
export interface TlvFrame {
    topic: string
    buffer: ArrayBuffer
    view: DataView
    entries: Map<number, TlvEntry>
    /** 整帧字节数 */
    bytes: number
}

/** 解析一帧二进制数据；magic/version 不匹配时返回 null。 */
export function parseFrame(buffer: ArrayBuffer): TlvFrame | null {
    if (buffer.byteLength < TLV_HEADER_SIZE) return null
    const view = new DataView(buffer)
    if (view.getUint16(0, true) !== 0x4c54) return null // "TL"
    if (view.getUint8(2) !== 1) return null             // version

    const entries = new Map<number, TlvEntry>()
    let topic = ''
    let offset = TLV_HEADER_SIZE

    while (offset + TLV_ENTRY_HEADER_SIZE <= buffer.byteLength) {
        const tag = view.getUint16(offset, true)
        const flags = view.getUint8(offset + 2)
        const length = view.getUint32(offset + 3, true)
        offset += TLV_ENTRY_HEADER_SIZE

        let aligned = false
        if (flags & TLV_FLAG_ALIGNED4) {
            aligned = true
            offset = (offset + 3) & ~3
        }
        if (offset + length > buffer.byteLength) return null

        entries.set(tag, { tag, offset, length, aligned })
        if (tag === TAGS.topic) {
            topic = new TextDecoder().decode(new Uint8Array(buffer, offset, length))
        }
        offset += length
    }

    return { topic, buffer, view, entries, bytes: buffer.byteLength }
}

/* ---------- 类型化读取 ---------- */

export function readUint64(frame: TlvFrame, tag: number): number {
    const e = frame.entries.get(tag)
    if (!e || e.length < 8) return 0
    return Number(frame.view.getBigUint64(e.offset, true))
}

export function readUint32(frame: TlvFrame, tag: number): number {
    const e = frame.entries.get(tag)
    if (!e || e.length < 4) return 0
    return frame.view.getUint32(e.offset, true)
}

/**
 * 读取 float32 数组。
 * 对齐条目直接在原 buffer 上建立 Float32Array 视图（零拷贝）；
 * 未对齐条目按元素解码后返回新数组（退化为拷贝）。
 */
export function readFloat32Array(frame: TlvFrame, tag: number): Float32Array {
    const e = frame.entries.get(tag)
    if (!e) return new Float32Array(0)
    const count = Math.floor(e.length / 4)
    if (e.aligned) {
        return new Float32Array(frame.buffer, e.offset, count)
    }
    const out = new Float32Array(count)
    for (let i = 0; i < count; i++) {
        out[i] = frame.view.getFloat32(e.offset + i * 4, true)
    }
    return out
}
