<script setup lang="ts">
/**
 * 设置行：左侧标签 + 说明，右侧控件（通过插槽传入）
 */
defineProps<{
    /** 设置项名称 */
    label: string
    /** 设置项说明，可选 */
    description?: string
}>()
</script>

<template>
    <div class="setting-row">
        <div class="row-info">
            <span class="row-label">{{ label }}</span>
            <p v-if="description" class="row-desc">{{ description }}</p>
        </div>

        <div class="row-control">
            <slot />
        </div>
    </div>
</template>

<style scoped>

.setting-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 10px 0;
}

/* 多行之间加分隔线 */
.setting-row + .setting-row {
    border-top: 1px solid var(--border-subtle);
}

.row-label {
    font-size: 13px;
    color: var(--text-primary);
}

.row-desc {
    margin-top: 2px;
    font-size: 12px;
    color: var(--text-tertiary);
}

.row-control {
    display: flex;
    align-items: center;
    flex-shrink: 0;
}

</style>
