<script setup lang="ts">
/**
 * 页面基础容器：统一页头（标题 + 描述）结构
 */
defineProps<{
    /** 页面标题 */
    title: string
    /** 页面描述，可选 */
    description?: string
}>()
</script>

<template>
    <div class="page-container">
        <header class="page-header">
            <h1 class="page-title">{{ title }}</h1>
            <p v-if="description" class="page-desc">{{ description }}</p>
        </header>

        <div class="page-body">
            <slot />
        </div>
    </div>
</template>

<style scoped>

.page-header {
    margin-bottom: 16px;
}

.page-title {
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
}

.page-desc {
    margin-top: 4px;
    font-size: 13px;
    color: var(--text-secondary);
}

</style>
