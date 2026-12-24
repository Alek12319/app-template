<script setup lang="ts">
/**
 * 折叠面板：点击标题展开 / 收起内容区域
 * - 用 v-model 绑定展开状态；不绑定时由组件自己维护（初始值取 defaultOpen）
 * - extra 插槽：标题行右侧的附加内容（按钮等交互元素请放这里，不要放进默认插槽的标题区）
 */
import { computed, ref } from 'vue'
import { DownOutlined } from '@ant-design/icons-vue'

const props = withDefaults(defineProps<{
    /** 面板标题 */
    title: string
    /** 不绑定 v-model 时的初始展开状态 */
    defaultOpen?: boolean
}>(), {
    defaultOpen: false,
})

// 显式声明 default: undefined：否则未绑定时 Vue 会把布尔值缺失转为 false，defaultOpen 不生效
const model = defineModel<boolean | undefined>({ default: undefined })
const inner = ref(props.defaultOpen)

const isOpen = computed(() => model.value ?? inner.value)

function toggle() {
    if (model.value !== undefined) {
        model.value = !model.value
    } else {
        inner.value = !inner.value
    }
}
</script>

<template>
    <section class="collapse" :class="{ open: isOpen }">
        <div class="collapse-header">
            <button class="collapse-trigger" type="button" :aria-expanded="isOpen" @click="toggle">
                <span class="collapse-title">{{ title }}</span>
                <DownOutlined class="collapse-arrow" />
            </button>
            <slot name="extra" />
        </div>
        <!-- 收起时内容不可聚焦；grid-template-rows 0fr → 1fr 实现高度过渡 -->
        <div class="collapse-body" :inert="!isOpen">
            <div class="collapse-inner">
                <slot />
            </div>
        </div>
    </section>
</template>

<style scoped>
.collapse {
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-surface);
}

.collapse-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-right: 12px;
}

/* 标题区占满整行，点击任意位置都能切换 */
.collapse-trigger {
    display: flex;
    align-items: center;
    gap: 8px;
    flex: 1;
    min-width: 0;
    min-height: 36px;
    padding: 0 12px;
    border: none;
    border-radius: 6px;
    background-color: transparent;
    color: var(--text-primary);
    font-size: 13px;
    text-align: left;
    cursor: pointer;
}

.collapse-trigger:hover {
    background-color: var(--bg-hover);
}

.collapse-trigger:focus-visible {
    outline: none;
    box-shadow: inset 0 0 0 2px var(--brand);
}

/* 箭头在标题行最右侧：收起时指向右，展开时指向下 */
.collapse-arrow {
    flex-shrink: 0;
    font-size: 10px;
    color: var(--text-tertiary);
    transition: transform 0.2s;
    transform: rotate(-90deg);
}

.collapse.open .collapse-arrow {
    transform: rotate(0);
}

.collapse-title {
    flex: 1;
    min-width: 0;
    font-weight: 500;
}

.collapse-body {
    display: grid;
    grid-template-rows: 0fr;
    transition: grid-template-rows 0.2s ease;
}

.collapse.open .collapse-body {
    grid-template-rows: 1fr;
}

.collapse-inner {
    min-height: 0;
    overflow: hidden;
}

/* 内容区的内边距放在自身上，收起后不会留出空白 */
.collapse-inner > :deep(*) {
    margin: 0 12px;
    padding-bottom: 12px;
}
</style>
