<script setup lang="ts">
/**
 * 标签控件：用于状态标记
 * - variant: default / info（品牌色）/ success / warning / danger
 */
withDefaults(defineProps<{
    variant?: 'default' | 'info' | 'success' | 'warning' | 'danger'
}>(), {
    variant: 'default',
})
</script>

<template>
    <span class="tag" :class="variant">
        <slot />
    </span>
</template>

<style scoped>
.tag {
    display: inline-flex;
    align-items: center;
    height: 20px;
    padding: 0 8px;
    border-radius: 4px;
    background-color: var(--bg-muted);
    color: var(--text-secondary);
    font-size: 12px;
    line-height: 1;
    white-space: nowrap;
}

.tag.info {
    background-color: var(--brand-subtle);
    color: var(--brand);
}

.tag.success {
    background-color: var(--success-bg);
    color: var(--success);
}

.tag.warning {
    background-color: var(--warning-bg);
    color: var(--warning);
}

.tag.danger {
    background-color: var(--danger-bg);
    color: var(--danger);
}
</style>
