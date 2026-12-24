<script setup lang="ts">
/**
 * 数字输入框：v-model 双向绑定数字，带步进按钮
 */
const model = defineModel<number>({ default: 0 })

const props = withDefaults(defineProps<{
    min?: number
    max?: number
    step?: number
    disabled?: boolean
}>(), {
    min: -Infinity,
    max: Infinity,
    step: 1,
    disabled: false,
})

function clamp(value: number): number {
    return Math.min(props.max, Math.max(props.min, value))
}

function stepBy(delta: number) {
    if (props.disabled) return
    model.value = clamp(model.value + delta)
}

function onInput(e: Event) {
    const value = parseFloat((e.target as HTMLInputElement).value)
    if (!Number.isNaN(value)) model.value = clamp(value)
}
</script>

<template>
    <div class="number-input" :class="{ disabled }">
        <button class="step-btn" :disabled="disabled" @click="stepBy(-step)">−</button>
        <input
            class="number-input-field"
            type="number"
            :value="model"
            :min="min === -Infinity ? undefined : min"
            :max="max === Infinity ? undefined : max"
            :step="step"
            :disabled="disabled"
            @change="onInput"
        />
        <button class="step-btn" :disabled="disabled" @click="stepBy(step)">+</button>
    </div>
</template>

<style scoped>
.number-input {
    display: inline-flex;
    align-items: stretch;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-surface);
    overflow: hidden;
    transition: border-color 0.15s, box-shadow 0.15s;
}

.number-input:focus-within {
    border-color: var(--brand);
    box-shadow: 0 0 0 2px var(--brand-subtle);
}

.number-input.disabled {
    background-color: var(--bg-muted);
    opacity: 0.7;
}

.step-btn {
    width: 24px;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    font-size: 13px;
    cursor: pointer;
    transition: background-color 0.15s;
}

.step-btn:hover:not(:disabled) {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}

.step-btn:disabled {
    cursor: not-allowed;
}

.number-input-field {
    width: 56px;
    height: 26px;
    border: none;
    border-left: 1px solid var(--border-subtle);
    border-right: 1px solid var(--border-subtle);
    background: transparent;
    color: var(--text-primary);
    font-size: 13px;
    text-align: center;
    outline: none;
    -moz-appearance: textfield;
    appearance: textfield;
}

/* 隐藏原生 number 的上下箭头（用自绘步进按钮替代） */
.number-input-field::-webkit-outer-spin-button,
.number-input-field::-webkit-inner-spin-button {
    -webkit-appearance: none;
    margin: 0;
}
</style>
