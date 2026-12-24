<script setup lang="ts">
/**
 * 设置卡片：分组展示设置项，页面中上下堆叠使用
 * - collapsible: 标题可点击折叠；用 v-model:open 绑定展开状态，不绑定时默认展开（取 defaultOpen）
 */
import { computed, ref } from 'vue'
import { DownOutlined } from '@ant-design/icons-vue'

const props = withDefaults(defineProps<{
    /** 卡片标题 */
    title: string
    /** 卡片描述，可选 */
    description?: string
    /** 是否可折叠 */
    collapsible?: boolean
    /** 不绑定 v-model:open 时的初始展开状态 */
    defaultOpen?: boolean
}>(), {
    description: '',
    collapsible: false,
    defaultOpen: true,
})

const model = defineModel<boolean | undefined>('open', { default: undefined })
const inner = ref(props.defaultOpen)

const isOpen = computed(() => model.value ?? inner.value)

function toggle() {
    if (!props.collapsible) {
        return
    }
    if (model.value !== undefined) {
        model.value = !model.value
    } else {
        inner.value = !inner.value
    }
}
</script>

<template>
    <section class="setting-card" :class="{ collapsible, open: isOpen }">
        <header class="card-header">
            <!-- 可折叠时标题区是按钮；不可折叠时保持普通布局，交互元素才能放进 header-extra -->
            <component
                :is="collapsible ? 'button' : 'div'"
                class="card-heading"
                v-bind="collapsible ? { type: 'button', 'aria-expanded': String(isOpen) } : {}"
                @click="toggle"
            >
                <template v-if="collapsible">
                    <div class="card-heading-text">
                        <h2 class="card-title">{{ title }}</h2>
                        <p v-if="description" class="card-desc">{{ description }}</p>
                    </div>
                    <DownOutlined class="card-arrow" />
                </template>
                <template v-else>
                    <h2 class="card-title">{{ title }}</h2>
                    <p v-if="description" class="card-desc">{{ description }}</p>
                </template>
            </component>
            <!-- 标题行右侧扩展区：状态标签、操作按钮等 -->
            <div v-if="$slots['header-extra']" class="card-extra">
                <slot name="header-extra" />
            </div>
        </header>

        <!-- 可折叠时用 grid-template-rows 0fr → 1fr 做高度过渡，收起后内容不可聚焦 -->
        <div class="card-body" :class="{ collapsible }" :inert="collapsible && !isOpen">
            <div class="card-body-inner">
                <slot />
            </div>
        </div>
    </section>
</template>

<style scoped>

.setting-card {
    padding: 16px;
    border: 1px solid var(--border-default);
    border-radius: 8px;
    background-color: var(--bg-surface);
}

.card-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 8px;
}

/* 可折叠：标题按钮占满左侧，hover 反馈与卡片圆角一致 */
.setting-card.collapsible .card-header {
    margin: -4px 0 4px;
    transition: margin 0.2s ease;
}

.setting-card.collapsible:not(.open) .card-header {
    margin-bottom: 0;
}

button.card-heading {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    flex: 1;
    min-width: 0;
    margin: -4px 0 -4px -4px;
    padding: 4px;
    border: none;
    border-radius: 6px;
    background-color: transparent;
    text-align: left;
    cursor: pointer;
}

button.card-heading:hover {
    background-color: var(--bg-hover);
}

button.card-heading:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--brand-subtle), 0 0 0 3px var(--brand);
}

.card-heading-text {
    flex: 1;
    min-width: 0;
}

/* 箭头在标题行右侧：收起时指向右，展开时指向下 */
.card-arrow {
    flex-shrink: 0;
    margin-top: 5px;
    margin-left: auto;
    padding-left: 8px;
    font-size: 10px;
    color: var(--text-tertiary);
    transition: transform 0.2s;
    transform: rotate(-90deg);
}

.setting-card.collapsible.open .card-arrow {
    transform: rotate(0);
}

.card-body.collapsible {
    display: grid;
    grid-template-rows: 1fr;
    transition: grid-template-rows 0.2s ease;
}

.setting-card.collapsible:not(.open) .card-body.collapsible {
    grid-template-rows: 0fr;
}

.card-body.collapsible .card-body-inner {
    min-height: 0;
    overflow: hidden;
}

.card-extra {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
}

.card-title {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
}

.card-desc {
    margin-top: 2px;
    font-size: 12px;
    color: var(--text-tertiary);
}

</style>
