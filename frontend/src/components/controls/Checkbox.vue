<script setup lang="ts">
/**
 * 复选框：v-model 双向绑定布尔值
 * - indeterminate: 半选状态（仅外观，用于“全选”框表示部分选中）
 */
const model = defineModel<boolean>({ default: false })

withDefaults(defineProps<{
    /** 文本标签，也可用默认插槽 */
    label?: string
    disabled?: boolean
    /** 半选：显示为横线 */
    indeterminate?: boolean
}>(), {
    label: '',
    disabled: false,
    indeterminate: false,
})
</script>

<template>
    <label class="checkbox" :class="{ checked: model && !indeterminate, indeterminate, disabled }">
        <input v-model="model" type="checkbox" :disabled="disabled" />
        <span class="box">
            <span class="check">{{ indeterminate ? '−' : '✓' }}</span>
        </span>
        <span class="label"><slot>{{ label }}</slot></span>
    </label>
</template>

<style scoped>
.checkbox {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    /* 隐藏的原生 input 绝对定位到 label 自身：否则它的位置不跟随滚动容器，获得焦点时浏览器会把整页滚走 */
    position: relative;
    cursor: pointer;
    user-select: none;
}

/* 原生 checkbox 只负责语义与键盘可访问性，视觉由自绘 box 承担 */
.checkbox input {
    position: absolute;
    top: 0;
    left: 0;
    width: 1px;
    height: 1px;
    margin: 0;
    opacity: 0;
}

.box {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    border: 1px solid var(--border-strong);
    border-radius: 4px;
    background-color: var(--bg-surface);
    transition: background-color 0.15s, border-color 0.15s;
}

.check {
    color: #fff;
    font-size: 11px;
    line-height: 1;
    opacity: 0;
    transform: scale(0.5);
    transition: opacity 0.15s, transform 0.15s;
}

.checkbox:hover .box {
    border-color: var(--brand);
}

.checkbox.checked .box,
.checkbox.indeterminate .box {
    border-color: var(--brand);
    background-color: var(--brand);
}

.checkbox.checked .check,
.checkbox.indeterminate .check {
    opacity: 1;
    transform: scale(1);
}

.checkbox input:focus-visible + .box {
    box-shadow: 0 0 0 2px var(--brand-subtle), 0 0 0 3px var(--brand);
}

.label {
    font-size: 13px;
    color: var(--text-primary);
}

.checkbox.disabled {
    cursor: not-allowed;
    opacity: 0.5;
}
</style>
