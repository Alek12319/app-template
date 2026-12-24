<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { EventService, StreamService } from '../../bindings/changeme/internal/stream'
import {
    TAGS,
    getStream,
    onEvent,
    parseFrame,
    readFloat32Array,
    readUint32,
    type TlvFrame,
    type StreamClient,
} from '../transport'
import PageContainer from '../components/PageContainer.vue'
import SettingCard from '../components/SettingCard.vue'
import Button from '../components/controls/Button.vue'
import Tag from '../components/controls/Tag.vue'

/* ---------- 连接与订阅 ---------- */

// 共享连接由 transport/bus 管理，组件只负责订阅与取消
let client: StreamClient | null = null
let unsubscribe: (() => void) | null = null
let offEvent: (() => void) | null = null

const connected = ref(false)
const streaming = ref(false)
const error = ref('')

const canvasRef = ref<HTMLCanvasElement | null>(null)

/* ---------- 实时统计 ---------- */

const fps = ref(0)
const frameIndex = ref(0)
const bytesPerFrame = ref(0)
const zeroCopy = ref(false)

let frameCounter = 0
let fpsTimer: number | undefined

/* ---------- 事件总线（JSON 信令，后端可主动广播） ---------- */

interface BusLogItem {
    time: string
    event: string
    payload: unknown
}

const busLog = ref<BusLogItem[]>([])

function logEvent(event: string, payload: unknown) {
    busLog.value.unshift({
        time: new Date().toLocaleTimeString(),
        event,
        payload,
    })
    if (busLog.value.length > 8) busLog.value.pop()
}

/** 通过 bindings 让后端广播一条测试事件（后端 → 所有订阅者） */
async function emitTestEvent() {
    await EventService.Emit('app', 'test-ping', {
        message: '来自前端的测试事件',
        at: Date.now(),
    })
}

/* ---------- JSON 对照 ---------- */

const comparing = ref(false)
const comparison = ref<{
    tlvFps: number
    tlvBytes: number
    jsonBytes: number
    tlvParseUs: number
    jsonParseUs: number
} | null>(null)

/* ---------- 波形绘制 ---------- */

function draw(samples: Float32Array) {
    const canvas = canvasRef.value
    if (!canvas) return
    const ctx = canvas.getContext('2d')
    if (!ctx) return

    const dpr = window.devicePixelRatio || 1
    const w = canvas.clientWidth
    const h = canvas.clientHeight
    if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
        canvas.width = Math.round(w * dpr)
        canvas.height = Math.round(h * dpr)
    }

    const styles = getComputedStyle(canvas)
    const border = styles.getPropertyValue('--border-subtle').trim()
    const brand = styles.getPropertyValue('--brand').trim()

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    ctx.clearRect(0, 0, w, h)

    // 中线
    ctx.strokeStyle = border
    ctx.lineWidth = 1
    ctx.beginPath()
    ctx.moveTo(0, h / 2)
    ctx.lineTo(w, h / 2)
    ctx.stroke()

    // 波形
    ctx.strokeStyle = brand
    ctx.lineWidth = 1.5
    ctx.beginPath()
    const n = samples.length
    if (n > 1) {
        for (let i = 0; i < n; i++) {
            const x = (i / (n - 1)) * w
            const y = h / 2 - samples[i] * h * 0.45
            if (i === 0) ctx.moveTo(x, y)
            else ctx.lineTo(x, y)
        }
    }
    ctx.stroke()
}

/* ---------- 帧处理 ---------- */

function onFrame(frame: TlvFrame) {
    frameCounter++
    frameIndex.value = readUint32(frame, TAGS.frameIndex)
    bytesPerFrame.value = frame.bytes
    zeroCopy.value = frame.entries.get(TAGS.samples)?.aligned ?? false
    draw(readFloat32Array(frame, TAGS.samples))
}

/* ---------- 推流控制 ---------- */

async function refreshStreamingState() {
    streaming.value = await StreamService.IsDemoRunning()
}

async function toggleStream() {
    try {
        if (streaming.value) await StreamService.StopDemo()
        else await StreamService.StartDemo()
        await refreshStreamingState()
    } catch (err) {
        error.value = String(err)
    }
}

/* ---------- JSON 对照（同为 1024 点 float32） ---------- */

async function runComparison() {
    if (!client || comparing.value) return
    comparing.value = true
    comparison.value = null
    try {
        if (!(await StreamService.IsDemoRunning())) await StreamService.StartDemo()

        // TLV：接收 100 帧，统计送达帧率、单帧体积、单帧解析耗时
        const tlv = await new Promise<{ fps: number; bytes: number; parseUs: number }>(resolve => {
            let count = 0
            let totalParse = 0
            let first = 0
            const un = client!.subscribe('wave', f => {
                const t0 = performance.now()
                parseFrame(f.buffer) // 独立测一次纯解析耗时
                totalParse += performance.now() - t0
                if (!first) first = performance.now()
                if (++count === 100) {
                    un()
                    resolve({
                        fps: 100000 / (performance.now() - first),
                        bytes: f.bytes,
                        parseUs: (totalParse / 100) * 1000,
                    })
                }
            })
        })

        // JSON：同样数据经 bindings 取回，测 stringify 体积与 parse 耗时
        const arr = await StreamService.GetDemoWaveJSON()
        const jsonStr = JSON.stringify(arr)
        const j0 = performance.now()
        for (let i = 0; i < 100; i++) JSON.parse(jsonStr)
        const jsonParseUs = ((performance.now() - j0) / 100) * 1000

        comparison.value = {
            tlvFps: tlv.fps,
            tlvBytes: tlv.bytes,
            jsonBytes: jsonStr.length,
            tlvParseUs: tlv.parseUs,
            jsonParseUs,
        }
    } catch (err) {
        error.value = String(err)
    } finally {
        comparing.value = false
    }
}

/* ---------- 生命周期 ---------- */

onMounted(async () => {
    try {
        client = await getStream()
        connected.value = true
        unsubscribe = client.subscribe('wave', onFrame)

        // 监听 app 主题上的全部事件：后端主动通知（如推流启停）会进入日志
        offEvent = await onEvent('app', '*', (payload, event) => logEvent(event, payload))

        fpsTimer = window.setInterval(() => {
            fps.value = frameCounter
            frameCounter = 0
        }, 1000)

        await refreshStreamingState()
        // 默认开启推流，进入页面即可看到波形
        if (!streaming.value) await StreamService.StartDemo()
        streaming.value = true
    } catch (err) {
        error.value = String(err)
    }
})

onBeforeUnmount(() => {
    if (fpsTimer) clearInterval(fpsTimer)
    unsubscribe?.()
    offEvent?.()
})

function formatBytes(n: number): string {
    return n >= 1024 ? `${(n / 1024).toFixed(1)} KB` : `${n} B`
}
</script>

<template>
    <PageContainer title="推流演示" description="WebSocket + TLV 二进制帧：Go 端 30fps 推送 1024 点波形，前端零拷贝解析渲染。">
        <SettingCard title="实时波形" description="订阅 wave 主题，Float32Array 直接视图化采样数据。">
            <template #header-extra>
                <Tag :variant="connected ? 'success' : 'danger'">
                    {{ connected ? 'WS 已连接' : '未连接' }}
                </Tag>
                <Tag :variant="streaming ? 'success' : 'default'">
                    {{ streaming ? '推流中' : '已停止' }}
                </Tag>
                <Button size="sm" :variant="streaming ? 'default' : 'primary'" @click="toggleStream">
                    {{ streaming ? '停止推流' : '开始推流' }}
                </Button>
            </template>

            <div class="wave-wrap">
                <canvas ref="canvasRef" class="wave-canvas"></canvas>
            </div>

            <p v-if="error" class="stream-error">{{ error }}</p>

            <div class="stats-grid">
                <div class="stat">
                    <span class="stat-value">{{ fps }}</span>
                    <span class="stat-label">帧 / 秒</span>
                </div>
                <div class="stat">
                    <span class="stat-value">{{ formatBytes(bytesPerFrame) }}</span>
                    <span class="stat-label">单帧体积</span>
                </div>
                <div class="stat">
                    <span class="stat-value">{{ frameIndex }}</span>
                    <span class="stat-label">帧序号</span>
                </div>
                <div class="stat">
                    <span class="stat-value" :class="zeroCopy ? 'ok' : 'warn'">
                        {{ zeroCopy ? '是' : '否' }}
                    </span>
                    <span class="stat-label">零拷贝视图</span>
                </div>
            </div>
        </SettingCard>

        <SettingCard title="事件总线" description="JSON 信令走同一条连接的文本帧：后端可主动广播，前端按 topic + event 监听。">
            <template #header-extra>
                <Button size="sm" @click="emitTestEvent">广播测试事件</Button>
            </template>

            <div v-if="busLog.length" class="event-log">
                <div v-for="(item, i) in busLog" :key="i" class="event-item">
                    <span class="event-time">{{ item.time }}</span>
                    <Tag variant="success">{{ item.event }}</Tag>
                    <code class="event-payload">{{ JSON.stringify(item.payload) }}</code>
                </div>
            </div>
            <p v-else class="hint">启动/停止推流，或点击“广播测试事件”，后端通知会显示在这里。</p>
        </SettingCard>

        <SettingCard title="TLV vs JSON 对照" description="同样 1024 个 float32：体积与解析耗时对比。">
            <template #header-extra>
                <Button size="sm" :disabled="comparing" @click="runComparison">
                    {{ comparing ? '测量中…' : '开始对照' }}
                </Button>
            </template>

            <div v-if="comparison" class="stats-grid">
                <div class="stat">
                    <span class="stat-value">{{ comparison.tlvFps.toFixed(0) }}</span>
                    <span class="stat-label">TLV 送达帧率</span>
                </div>
                <div class="stat">
                    <span class="stat-value">
                        {{ formatBytes(comparison.tlvBytes) }}
                        <em class="vs">/ {{ formatBytes(comparison.jsonBytes) }}</em>
                    </span>
                    <span class="stat-label">单帧体积 TLV / JSON</span>
                </div>
                <div class="stat">
                    <span class="stat-value">
                        {{ comparison.tlvParseUs.toFixed(1) }} µs
                        <em class="vs">/ {{ comparison.jsonParseUs.toFixed(1) }} µs</em>
                    </span>
                    <span class="stat-label">解析耗时 TLV / JSON</span>
                </div>
            </div>
            <p v-else class="hint">点击“开始对照”，接收 100 帧后给出统计。</p>
        </SettingCard>
    </PageContainer>
</template>

<style scoped>
.wave-wrap {
    height: 260px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-body);
    overflow: hidden;
}

.wave-canvas {
    width: 100%;
    height: 100%;
    display: block;
}

.stream-error {
    margin-top: 8px;
    color: var(--danger);
    font-size: 13px;
}

.stats-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 12px;
    margin-top: 16px;
}

.stat {
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 10px 12px;
    border: 1px solid var(--border-subtle);
    border-radius: 6px;
    background-color: var(--bg-surface);
}

.stat-value {
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
    font-variant-numeric: tabular-nums;
}

.stat-value.ok {
    color: var(--success);
}

.stat-value.warn {
    color: var(--warning);
}

.stat-label {
    font-size: 12px;
    color: var(--text-secondary);
}

.vs {
    font-style: normal;
    font-size: 13px;
    font-weight: 400;
    color: var(--text-secondary);
}

.hint {
    margin: 0;
    font-size: 13px;
    color: var(--text-secondary);
}

.event-log {
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.event-item {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 13px;
}

.event-time {
    color: var(--text-tertiary);
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
}

.event-payload {
    color: var(--text-secondary);
    font-size: 12px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>
