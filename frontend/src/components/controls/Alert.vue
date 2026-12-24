<script setup lang="ts">
/**
 * 行内横幅：留在页面内容中显示提示信息，不会自动消失
 * - variant: info（品牌色）/ success / warning / danger
 * - closable: 显示右上角关闭按钮；关闭后触发 close 事件并隐藏
 * - actions 插槽：放“重试”等操作按钮
 */
import { ref } from 'vue'
import {
    CheckCircleOutlined,
    CloseCircleOutlined,
    CloseOutlined,
    ExclamationCircleOutlined,
    InfoCircleOutlined,
} from '@ant-design/icons-vue'

withDefaults(defineProps<{
    variant?: 'info' | 'success' | 'warning' | 'danger'
    /** 标题，可选；不传时只显示内容 */
    title?: string
    closable?: boolean
}>(), {
    variant: 'info',
    title: '',
    closable: false,
})

const emit = defineEmits<{
    close: []
}>()

const icons = {
    info: InfoCircleOutlined,
    success: CheckCircleOutlined,
    warning: ExclamationCircleOutlined,
    danger: CloseCircleOutlined,
}

const visible = ref(true)

function close() {
    visible.value = false
    emit('close')
}
</script>

<template>
    <div v-if="visible" class="alert" :class="variant" role="alert">
        <component :is="icons[variant]" class="alert-icon" />
        <div class="alert-body">
            <div v-if="title" class="alert-title">{{ title }}</div>
            <div class="alert-content"><slot /></div>
        </div>
        <div v-if="$slots.actions" class="alert-actions">
            <slot name="actions" />
        </div>
        <button v-if="closable" class="alert-close" aria-label="关闭" @click="close">
            <CloseOutlined />
        </button>
    </div>
</template>

<style scoped>
.alert {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 10px 12px;
    border: 1px solid var(--brand-border);
    border-radius: 6px;
    background-color: var(--brand-subtle);
    color: var(--text-primary);
}

.alert.success {
    border-color: var(--success-border);
    background-color: var(--success-bg);
}

.alert.warning {
    border-color: var(--warning-border);
    background-color: var(--warning-bg);
}

.alert.danger {
    border-color: var(--danger-border);
    background-color: var(--danger-bg);
}

.alert-icon {
    flex-shrink: 0;
    margin-top: 3px;
    font-size: 14px;
    color: var(--brand);
}

.alert.success .alert-icon {
    color: var(--success);
}

.alert.warning .alert-icon {
    color: var(--warning);
}

.alert.danger .alert-icon {
    color: var(--danger);
}

.alert-body {
    flex: 1;
    min-width: 0;
}

.alert-title {
    font-size: 13px;
    font-weight: 600;
    line-height: 20px;
}

.alert-content {
    font-size: 13px;
    line-height: 20px;
    color: var(--text-secondary);
}

.alert-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
}

.alert-close {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 4px;
    background-color: transparent;
    color: var(--text-tertiary);
    font-size: 12px;
    cursor: pointer;
}

.alert-close:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}
</style>
