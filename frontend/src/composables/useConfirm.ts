import { ref } from 'vue'

/** 确认对话框配置 */
export interface ConfirmOptions {
    /** 标题，默认“请确认” */
    title?: string
    /** 正文内容 */
    content: string
    /** 确认按钮文字，默认“确定” */
    okText?: string
    /** 取消按钮文字，默认“取消” */
    cancelText?: string
    /** 是否为危险操作（确认按钮显示为红色） */
    danger?: boolean
}

interface ConfirmState extends Required<ConfirmOptions> {
    open: boolean
}

const state = ref<ConfirmState>(createState({ content: '' }, false))
let resolver: ((ok: boolean) => void) | null = null

function createState(options: ConfirmOptions, open: boolean): ConfirmState {
    return {
        open,
        title: options.title ?? '请确认',
        content: options.content,
        okText: options.okText ?? '确定',
        cancelText: options.cancelText ?? '取消',
        danger: options.danger ?? false,
    }
}

/**
 * 确认对话框：const ok = await confirmDialog({ content: '确定删除吗？' })
 * 用户点“确定”返回 true；点“取消”、按 Esc、点遮罩都返回 false。
 * 需要在根组件挂载一次 DialogHost。
 */
export function confirmDialog(options: ConfirmOptions): Promise<boolean> {
    // 已有对话框打开时，视为取消了上一个
    if (resolver) {
        resolver(false)
    }
    return new Promise(resolve => {
        resolver = resolve
        state.value = createState(options, true)
    })
}

/** 供 DialogHost 读取当前状态 */
export function useConfirmState() {
    return state
}

/** 供 DialogHost 关闭对话框并回传结果 */
export function closeConfirm(ok: boolean) {
    state.value.open = false
    resolver?.(ok)
    resolver = null
}
