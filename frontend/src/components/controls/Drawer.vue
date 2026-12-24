<script setup lang="ts">
/**
 * 侧边抽屉：从右侧滑出的面板，常用于展示列表某一行的详情或编辑表单
 * - 用 v-model（默认绑定）控制显示；用户主动关闭时触发 close 事件
 * - width: 面板宽度（数字单位 px）
 * - maskClosable: 点击遮罩是否关闭；按 Esc 总是关闭
 * - footer 插槽：底部按钮区
 */
import { nextTick, onBeforeUnmount, useTemplateRef, watch } from 'vue'
import { CloseOutlined } from '@ant-design/icons-vue'

const props = withDefaults(defineProps<{
    /** 面板标题 */
    title: string
    /** 面板宽度（数字单位 px） */
    width?: number | string
    /** 点击遮罩是否关闭 */
    maskClosable?: boolean
}>(), {
    width: 420,
    maskClosable: true,
})

const emit = defineEmits<{
    close: []
}>()

const open = defineModel<boolean>({ default: false })
const panel = useTemplateRef<HTMLElement>('panel')

function close() {
    open.value = false
    emit('close')
}

function onKeydown(ev: KeyboardEvent) {
    if (ev.key === 'Escape') {
        close()
    }
}

function onMaskClick() {
    if (props.maskClosable) {
        close()
    }
}

// 打开时监听 Esc，并把焦点移到面板上
watch(open, async (value) => {
    if (value) {
        window.addEventListener('keydown', onKeydown)
        await nextTick()
        panel.value?.focus()
    } else {
        window.removeEventListener('keydown', onKeydown)
    }
})

onBeforeUnmount(() => {
    window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
    <Teleport to="body">
        <Transition name="drawer">
            <div v-if="open" class="drawer-root">
                <div class="drawer-mask" @click="onMaskClick" />
                <div
                    ref="panel"
                    class="drawer-panel"
                    :style="{ width: typeof width === 'number' ? `${width}px` : width }"
                    role="dialog"
                    aria-modal="true"
                    :aria-label="title"
                    tabindex="-1"
                >
                    <header class="drawer-header">
                        <h2 class="drawer-title">{{ title }}</h2>
                        <button class="drawer-close" aria-label="关闭" @click="close">
                            <CloseOutlined />
                        </button>
                    </header>
                    <div class="drawer-body">
                        <slot />
                    </div>
                    <footer v-if="$slots.footer" class="drawer-footer">
                        <slot name="footer" />
                    </footer>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<style scoped>
.drawer-root {
    position: fixed;
    inset: 0;
    z-index: 1000;
}

.drawer-mask {
    position: absolute;
    inset: 0;
    background-color: rgb(0 0 0 / 0.45);
    transition: opacity 0.2s;
}

.drawer-panel {
    position: absolute;
    top: 0;
    right: 0;
    bottom: 0;
    display: flex;
    flex-direction: column;
    min-width: 0;
    border-left: 1px solid var(--border-default);
    background-color: var(--bg-surface);
    box-shadow: var(--shadow-lg);
    transition: transform 0.2s ease;
}

.drawer-panel:focus {
    outline: none;
}

.drawer-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-shrink: 0;
    height: 48px;
    padding: 0 16px 0 20px;
    border-bottom: 1px solid var(--border-subtle);
}

.drawer-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
}

.drawer-close {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border: none;
    border-radius: 4px;
    background-color: transparent;
    color: var(--text-tertiary);
    font-size: 14px;
    cursor: pointer;
}

.drawer-close:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}

.drawer-body {
    flex: 1;
    min-height: 0;
    padding: 16px 20px;
    overflow-y: auto;
    font-size: 13px;
    color: var(--text-primary);
}

.drawer-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    flex-shrink: 0;
    padding: 12px 20px;
    border-top: 1px solid var(--border-subtle);
}

/* 进出场：遮罩淡入淡出，面板从右侧滑入滑出 */
.drawer-enter-from .drawer-mask,
.drawer-leave-to .drawer-mask {
    opacity: 0;
}

.drawer-enter-from .drawer-panel,
.drawer-leave-to .drawer-panel {
    transform: translateX(100%);
}
</style>
