<script setup lang="ts">
/**
 * 远程页面控件：在应用内展示一个来自服务器的网页，服务器更新后内容随之更新。
 *
 * 网页运行在 iframe 里，自身具备完整的浏览器能力（请求服务器、上传、WebSocket 等），
 * 但默认拿不到应用的原生能力。需要调用本地后端时，网页引入 remote-bridge.js，
 * 通过 window.wails.call(method, args) 发起调用；本组件只放行
 * "来源在允许列表 + 方法在白名单" 的请求。
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { Browser, Dialogs } from '@wailsio/runtime'
import { StoreService } from '../../../bindings/changeme/internal/store'
import { UpdateService } from '../../../bindings/changeme/internal/updater'

type BridgeHandler = (args: Record<string, unknown>) => Promise<unknown>
type Args = Record<string, unknown>

const BRIDGE_SOURCE = 'wails-remote-bridge'

// 从参数里取一个必填字符串，缺失时抛错（错误信息会回传给远程页面）
function expectString(args: Args, name: string): string {
    const v = args[name]
    if (typeof v !== 'string' || v === '') throw new Error(`参数 ${name} 必须是非空字符串`)
    return v
}

/** 远程页面可调用的方法全集；allowedMethods 属性只能从中缩小范围 */
const METHOD_HANDLERS: Record<string, BridgeHandler> = {
    'store.get': (args) => StoreService.Get(expectString(args, 'bucket'), expectString(args, 'key')),
    'store.put': (args) =>
        StoreService.Put(expectString(args, 'bucket'), expectString(args, 'key'), args.value),
    'app.getVersion': () => UpdateService.CurrentVersion(),
    'app.openExternal': async (args) => {
        const url = expectString(args, 'url')
        if (!/^https?:\/\//i.test(url)) throw new Error('只允许打开 http / https 链接')
        await Browser.OpenURL(url)
    },
    'dialog.pickFile': async () => {
        try {
            const result = await Dialogs.OpenFile({ CanChooseFiles: true, AllowsMultipleSelection: false })
            return Array.isArray(result) ? result[0] ?? '' : result
        } catch (err) {
            // 用户点“取消”时 Wails 返回错误（cancelled by user），按“未选择”处理
            if (/cancelled by user/i.test(String(err))) return ''
            throw err
        }
    },
}

const props = withDefaults(defineProps<{
    /** 网页地址；支持相对路径（相对应用自身，用于本地演示页） */
    url: string
    /** 额外信任的来源（协议 + 域名 + 端口）；默认只信任 url 自身的来源 */
    allowedOrigins?: string[]
    /** 开放给远程页面的方法名，默认开放全部；传入的未知方法名会被忽略 */
    allowedMethods?: string[]
    /** 容器高度 */
    height?: string
    /** 加载超时（毫秒）：超过后显示"仍在加载"提示与重新加载按钮 */
    loadTimeout?: number
}>(), {
    allowedOrigins: () => [],
    allowedMethods: () => ['store.get', 'store.put', 'app.getVersion', 'app.openExternal', 'dialog.pickFile'],
    height: '640px',
    loadTimeout: 15000,
})

const emit = defineEmits<{
    /** 远程页面加载完成 */
    loaded: []
}>()

const frame = ref<HTMLIFrameElement | null>(null)
const loading = ref(true)
const slow = ref(false)
const frameKey = ref(0)
let slowTimer: ReturnType<typeof setTimeout> | undefined

// 与应用同源的页面（本地演示页）：去掉 allow-same-origin，让它在沙盒的"不透明来源"里运行，
// 摸不到应用窗口、也无法绕过白名单直接调 bindings。代价是这类页面用不了 localStorage，
// 消息来源会变成 "null"，只能靠 event.source 校验
const isLocalPage = computed(() => {
    try {
        return new URL(props.url, window.location.href).origin === window.location.origin
    } catch {
        return false
    }
})

const sandbox = computed(() => {
    const base = 'allow-scripts allow-forms allow-popups allow-popups-to-escape-sandbox'
    return isLocalPage.value ? base : `allow-same-origin allow-downloads ${base}`
})

// 允许的来源：url 自身的来源（本地页为 "null"）+ 额外允许列表
const allowedOriginSet = computed<Set<string>>(() => {
    const origins = new Set<string>()
    if (isLocalPage.value) {
        origins.add('null')
    } else {
        try {
            origins.add(new URL(props.url, window.location.href).origin)
        } catch {
            // 非法地址：模板里会提示，不信任任何来源
        }
    }
    for (const o of props.allowedOrigins) origins.add(o)
    return origins
})

// 实际开放的方法：全集 ∩ allowedMethods
const handlers = computed<Record<string, BridgeHandler>>(() => {
    const result: Record<string, BridgeHandler> = {}
    for (const name of props.allowedMethods) {
        const handler = METHOD_HANDLERS[name]
        if (handler) result[name] = handler
    }
    return result
})

const invalidUrl = computed(() => {
    try {
        const u = new URL(props.url, window.location.href)
        return /^https?:$/.test(u.protocol) ? '' : '只支持 http / https 地址'
    } catch {
        return '地址格式不正确'
    }
})

function onLoad() {
    loading.value = false
    slow.value = false
    clearTimeout(slowTimer)
    emit('loaded')
}

/** 重新加载远程页面（改变 key 让 iframe 重建） */
function reload() {
    loading.value = true
    slow.value = false
    clearTimeout(slowTimer)
    frameKey.value++
    armSlowTimer()
}

function armSlowTimer() {
    clearTimeout(slowTimer)
    slowTimer = setTimeout(() => { slow.value = true }, props.loadTimeout)
}

function onMessage(ev: MessageEvent<unknown>) {
    // 三重校验：来自我们的 iframe、来源在允许列表、消息格式正确
    if (!ev.source || ev.source !== frame.value?.contentWindow) return
    if (!allowedOriginSet.value.has(ev.origin)) return
    const msg = ev.data as { source?: string; id?: unknown; method?: unknown; args?: Args } | null
    if (!msg || msg.source !== BRIDGE_SOURCE || typeof msg.id !== 'string' || typeof msg.method !== 'string') return

    // 沙盒里的不透明来源（"null"）无法用 targetOrigin 匹配（传 "null" 会被浏览器静默丢弃），只能用 "*"。
    // 接收方是我们自己持有的 iframe 窗口，内容又是该页面自己请求的结果，不会发给其他来源
    const targetOrigin = ev.origin === 'null' ? '*' : ev.origin
    const respond = (payload: Record<string, unknown>) => {
        frame.value?.contentWindow?.postMessage({ source: BRIDGE_SOURCE, id: msg.id, ...payload }, targetOrigin)
    }
    const handler = handlers.value[msg.method]
    if (!handler) {
        respond({ ok: false, error: `应用未开放该方法：${msg.method}` })
        return
    }
    Promise.resolve()
        .then(() => handler(msg.args ?? {}))
        .then((data) => respond({ ok: true, data }), (err: unknown) => respond({ ok: false, error: String(err) }))
}

watch(() => props.url, () => { loading.value = true })

onMounted(() => {
    window.addEventListener('message', onMessage)
    armSlowTimer()
})
onBeforeUnmount(() => {
    window.removeEventListener('message', onMessage)
    clearTimeout(slowTimer)
})

defineExpose({ reload })
</script>

<template>
    <div class="remote-page" :style="{ height }">
        <iframe
            v-if="!invalidUrl"
            ref="frame"
            :key="frameKey"
            :src="url"
            class="remote-frame"
            :sandbox="sandbox"
            @load="onLoad"
        />

        <div v-if="invalidUrl" class="remote-state">
            <p class="state-title">无法加载远程页面</p>
            <p class="state-desc">{{ invalidUrl }}</p>
        </div>

        <div v-else-if="loading" class="remote-state">
            <p class="state-title">{{ slow ? '页面加载时间较长' : '正在加载…' }}</p>
            <p class="state-desc">{{ slow ? '请检查网络，或稍后重新加载。' : url }}</p>
            <button v-if="slow" class="state-btn" @click="reload">重新加载</button>
        </div>
    </div>
</template>

<style scoped>
.remote-page {
    position: relative;
    overflow: hidden;
    border: 1px solid var(--border-default);
    border-radius: 8px;
    background: var(--bg-surface);
}

.remote-frame {
    display: block;
    width: 100%;
    height: 100%;
    border: none;
    background: #fff;
}

.remote-state {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 16px;
    background: var(--bg-surface);
    color: var(--text-secondary);
    text-align: center;
}

.state-title {
    margin: 0;
    font-size: 13px;
    color: var(--text-primary);
}

.state-desc {
    margin: 0;
    max-width: 100%;
    font-size: 12px;
    overflow-wrap: anywhere;
}

.state-btn {
    margin-top: 6px;
    padding: 4px 14px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background: var(--bg-surface);
    color: var(--text-primary);
    font-size: 12px;
    cursor: pointer;
    transition: background-color 0.15s;
}

.state-btn:hover {
    background: var(--bg-hover);
}
</style>
