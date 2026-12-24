<script setup lang="ts">
/**
 * 文本输入框：v-model 双向绑定字符串
 */
const model = defineModel<string>({ default: '' })

withDefaults(defineProps<{
    placeholder?: string
    disabled?: boolean
    /** 显示清空按钮 */
    clearable?: boolean
    /** 原生 input type，默认 text */
    type?: string
}>(), {
    placeholder: '',
    disabled: false,
    clearable: false,
    type: 'text',
})
</script>

<template>
    <div class="text-input-wrap">
        <input
            v-model="model"
            class="text-input"
            :type="type"
            :placeholder="placeholder"
            :disabled="disabled"
        />
        <button
            v-if="clearable && model && !disabled"
            class="clear-btn"
            title="清空"
            @click="model = ''"
        >×</button>
    </div>
</template>

<style scoped>
.text-input-wrap {
    position: relative;
    display: inline-flex;
    align-items: center;
    width: 100%;
}

.text-input {
    width: 100%;
    height: 28px;
    padding: 0 8px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-surface);
    color: var(--text-primary);
    font-size: 13px;
    outline: none;
    transition: border-color 0.15s, box-shadow 0.15s;
}

.text-input::placeholder {
    color: var(--text-disabled);
}

.text-input:focus {
    border-color: var(--brand);
    box-shadow: 0 0 0 2px var(--brand-subtle);
}

.text-input:disabled {
    background-color: var(--bg-muted);
    color: var(--text-disabled);
    cursor: not-allowed;
}

.clear-btn {
    position: absolute;
    right: 4px;
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--text-tertiary);
    font-size: 14px;
    line-height: 1;
    cursor: pointer;
}

.clear-btn:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}
</style>
