<script setup lang="ts">
/**
 * 确认对话框容器：全应用只挂载一次（App.vue）
 * 业务代码通过 useConfirm 的 confirmDialog 触发，不直接使用本组件
 */
import { nextTick, onBeforeUnmount, useTemplateRef, watch } from 'vue'
import Button from '../controls/Button.vue'
import { closeConfirm, useConfirmState } from '../../composables/useConfirm'

const state = useConfirmState()
const cancelButton = useTemplateRef<InstanceType<typeof Button>>('cancelButton')

function close(ok: boolean) {
    closeConfirm(ok)
}

function onKeydown(ev: KeyboardEvent) {
    if (ev.key === 'Escape') {
        close(false)
    }
}

// 打开时把焦点放到“取消”上：误按回车不会触发危险操作
watch(() => state.value.open, async (open) => {
    if (open) {
        window.addEventListener('keydown', onKeydown)
        await nextTick()
        cancelButton.value?.$el?.focus()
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
        <Transition name="dialog">
            <div v-if="state.open" class="dialog-overlay" @click.self="close(false)">
                <div
                    class="dialog"
                    role="dialog"
                    aria-modal="true"
                    :aria-label="state.title"
                >
                    <h2 class="dialog-title">{{ state.title }}</h2>
                    <p class="dialog-content">{{ state.content }}</p>
                    <div class="dialog-footer">
                        <Button ref="cancelButton" @click="close(false)">{{ state.cancelText }}</Button>
                        <Button :variant="state.danger ? 'danger' : 'primary'" @click="close(true)">
                            {{ state.okText }}
                        </Button>
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<style scoped>
.dialog-overlay {
    position: fixed;
    inset: 0;
    z-index: 1000;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: rgb(0 0 0 / 0.45);
}

.dialog {
    width: 360px;
    padding: 20px;
    border: 1px solid var(--border-default);
    border-radius: 8px;
    background-color: var(--bg-elevated);
    box-shadow: var(--shadow-lg);
    transition: transform 0.15s;
}

.dialog-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
}

.dialog-content {
    margin-top: 10px;
    font-size: 13px;
    line-height: 22px;
    color: var(--text-secondary);
    word-break: break-word;
}

.dialog-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 20px;
}

.dialog-enter-from,
.dialog-leave-to {
    opacity: 0;
}

.dialog-enter-from .dialog {
    transform: scale(0.95);
}
</style>
