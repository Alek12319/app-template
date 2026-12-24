<script setup lang="ts">
/**
 * 按钮控件
 * - variant: default（默认）/ primary（主操作）/ danger（危险操作）/ ghost（无边框）
 * - size: sm / md
 */
withDefaults(defineProps<{
    variant?: 'default' | 'primary' | 'danger' | 'ghost'
    size?: 'sm' | 'md'
    disabled?: boolean
}>(), {
    variant: 'default',
    size: 'md',
    disabled: false,
})
</script>

<template>
    <button class="btn" :class="[variant, size]" :disabled="disabled">
        <slot />
    </button>
</template>

<style scoped>
.btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-surface);
    color: var(--text-primary);
    font-size: 13px;
    cursor: pointer;
    transition: border-color 0.15s, background-color 0.15s, color 0.15s;
}

.btn.md {
    height: 28px;
    padding: 0 14px;
}

.btn.sm {
    height: 22px;
    padding: 0 8px;
    font-size: 12px;
    border-radius: 4px;
}

.btn:hover {
    border-color: var(--brand);
    color: var(--brand);
}

/* 主操作 */
.btn.primary {
    border-color: var(--brand);
    background-color: var(--brand);
    color: #fff;
}

.btn.primary:hover {
    border-color: var(--brand-hover);
    background-color: var(--brand-hover);
    color: #fff;
}

/* 危险操作 */
.btn.danger {
    border-color: var(--danger);
    background-color: transparent;
    color: var(--danger);
}

.btn.danger:hover {
    background-color: var(--danger-bg);
    border-color: var(--danger);
    color: var(--danger);
}

/* 幽灵按钮 */
.btn.ghost {
    border-color: transparent;
    background-color: transparent;
}

.btn.ghost:hover {
    background-color: var(--bg-hover);
    border-color: transparent;
}

.btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
    pointer-events: none;
}

.btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--brand-subtle), 0 0 0 3px var(--brand);
}
</style>
