<script setup lang="ts">
/**
 * 单选组：环形单选按钮，配置驱动
 */
export interface RadioOption {
    label: string
    value: string | number
    disabled?: boolean
}

const model = defineModel<string | number>({ default: '' })

withDefaults(defineProps<{
    options: RadioOption[]
    disabled?: boolean
}>(), {
    disabled: false,
})
</script>

<template>
    <div class="radio-group" role="radiogroup">
        <label
            v-for="option in options"
            :key="option.value"
            class="radio"
            :class="{ checked: model === option.value, disabled: disabled || option.disabled }"
        >
            <input
                v-model="model"
                type="radio"
                :value="option.value"
                :disabled="disabled || option.disabled"
            />
            <span class="ring"><span class="dot" /></span>
            <span class="label">{{ option.label }}</span>
        </label>
    </div>
</template>

<style scoped>
.radio-group {
    display: inline-flex;
    align-items: center;
    gap: 16px;
    flex-wrap: wrap;
}

.radio {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    /* 隐藏的原生 input 绝对定位到 label 自身：否则它的位置不跟随滚动容器，获得焦点时浏览器会把整页滚走 */
    position: relative;
    cursor: pointer;
    user-select: none;
}

/* 原生 radio 只负责语义与键盘可访问性，视觉由自绘 ring 承担 */
.radio input {
    position: absolute;
    top: 0;
    left: 0;
    width: 1px;
    height: 1px;
    margin: 0;
    opacity: 0;
}

.ring {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    border: 1px solid var(--border-strong);
    border-radius: 50%;
    background-color: var(--bg-surface);
    transition: border-color 0.15s;
}

.dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background-color: var(--brand);
    opacity: 0;
    transform: scale(0.5);
    transition: opacity 0.15s, transform 0.15s;
}

.radio:hover .ring {
    border-color: var(--brand);
}

.radio.checked .ring {
    border-color: var(--brand);
}

.radio.checked .dot {
    opacity: 1;
    transform: scale(1);
}

.radio input:focus-visible + .ring {
    box-shadow: 0 0 0 2px var(--brand-subtle), 0 0 0 3px var(--brand);
}

.label {
    font-size: 13px;
    color: var(--text-primary);
}

.radio.disabled {
    cursor: not-allowed;
    opacity: 0.5;
}
</style>
