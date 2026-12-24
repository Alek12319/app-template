import { ref } from 'vue'

/** 轻提示类型 */
export type MessageType = 'success' | 'info' | 'warning' | 'error'

/** 单条提示 */
export interface MessageItem {
    id: number
    type: MessageType
    text: string
}

/** 单条提示的配置 */
export interface MessageOptions {
    /** 自动关闭时间（毫秒），默认 3000；传 0 表示不自动关闭 */
    duration?: number
}

// 全局单例：所有组件共享同一个列表，由 MessageHost 负责渲染
const items = ref<MessageItem[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let seed = 0

/** 最多同时显示的条数，超出的最早一条会被移除 */
const MAX_VISIBLE = 5

function remove(id: number) {
    clearTimeout(timers.get(id))
    timers.delete(id)
    const index = items.value.findIndex(item => item.id === id)
    if (index !== -1) {
        items.value.splice(index, 1)
    }
}

function show(type: MessageType, text: string, options?: MessageOptions): number {
    const item: MessageItem = { id: ++seed, type, text }
    items.value.push(item)
    if (items.value.length > MAX_VISIBLE) {
        remove(items.value[0].id)
    }
    const duration = options?.duration ?? 3000
    if (duration > 0) {
        timers.set(item.id, setTimeout(() => remove(item.id), duration))
    }
    return item.id
}

/**
 * 全局轻提示：message.success('保存成功')
 * 需要在根组件挂载一次 MessageHost。
 */
export const message = {
    /** 当前显示中的提示（只读） */
    items,
    /** 显示一条提示，返回可用于 message.close 的 id */
    show,
    success: (text: string, options?: MessageOptions) => show('success', text, options),
    info: (text: string, options?: MessageOptions) => show('info', text, options),
    warning: (text: string, options?: MessageOptions) => show('warning', text, options),
    error: (text: string, options?: MessageOptions) => show('error', text, options),
    /** 关闭指定提示 */
    close: remove,
    /** 关闭全部提示 */
    clear() {
        for (const item of items.value) {
            clearTimeout(timers.get(item.id))
        }
        timers.clear()
        items.value = []
    },
}

/** 与其他 composable 保持一致的调用方式：const msg = useMessage() */
export function useMessage() {
    return message
}
