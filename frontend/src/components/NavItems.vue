<script setup lang="ts">
import { ref, watch, type Component } from 'vue'
import { DownOutlined } from '@ant-design/icons-vue'

/** 导航项数据结构 */
export interface NavItemData {
    /** 唯一标识 */
    key: string
    /** 显示文本 */
    label: string
    /** 图标组件，可传入 @ant-design/icons-vue 中的图标 */
    icon?: Component
    /** 右侧徽标（数字或文本） */
    badge?: number | string
    /** 是否禁用 */
    disabled?: boolean
    /** 子导航项（支持两层） */
    children?: NavItemData[]
}

const props = withDefaults(defineProps<{
    /** 导航数据 */
    items?: NavItemData[]
    /** 默认展开所有含子项的节点 */
    defaultExpandAll?: boolean
    /** 折叠态：只显示图标，隐藏文字/徽标/子项 */
    collapsed?: boolean
}>(), {
    items: () => [],
    defaultExpandAll: false,
    collapsed: false,
})

const emit = defineEmits<{
    /** 选中叶子节点时触发 */
    select: [item: NavItemData]
}>()

/** 当前选中的 key（v-model:selectedKey） */
const selectedKey = defineModel<string>('selectedKey', { default: '' })

/* ---------- 展开 / 收起 ---------- */

/** 已展开的父节点 key 集合 */
const expandedKeys = ref<Set<string>>(new Set())

if (props.defaultExpandAll) {
    props.items.forEach(item => {
        if (item.children?.length) expandedKeys.value.add(item.key)
    })
}

function toggleExpand(key: string) {
    const next = new Set(expandedKeys.value)
    next.has(key) ? next.delete(key) : next.add(key)
    expandedKeys.value = next
}

function isExpanded(key: string) {
    return expandedKeys.value.has(key)
}

// 选中的是子项时，自动展开其父级
watch(selectedKey, key => {
    const parent = props.items.find(item => item.children?.some(c => c.key === key))
    if (parent && !expandedKeys.value.has(parent.key)) {
        const next = new Set(expandedKeys.value)
        next.add(parent.key)
        expandedKeys.value = next
    }
}, { immediate: true })

/* ---------- 点击 ---------- */

function handleClick(item: NavItemData) {
    if (item.disabled) return

    // 含子项的节点只负责展开/收起（折叠态下子项不可见，直接忽略）
    if (item.children?.length) {
        if (!props.collapsed) toggleExpand(item.key)
        return
    }

    selectedKey.value = item.key
    emit('select', item)
}

/** 子项中是否包含当前选中项 */
function isChildActive(item: NavItemData) {
    return !!item.children?.some(c => c.key === selectedKey.value)
}

</script>

<template>
    <div class="nav-items" :class="{ collapsed }">
        <div v-for="item in items" :key="item.key" class="nav-group">
            <div
                class="nav-item"
                :class="{
                    'has-children': item.children?.length,
                    expanded: isExpanded(item.key),
                    active: selectedKey === item.key,
                    'child-active': isChildActive(item),
                    disabled: item.disabled,
                }"
                :title="collapsed ? item.label : undefined"
                @click="handleClick(item)"
            >
                <component v-if="item.icon" :is="item.icon" class="icon" />
                <span v-if="!collapsed" class="label">{{ item.label }}</span>
                <span v-if="!collapsed && item.badge !== undefined" class="badge">{{ item.badge }}</span>
                <DownOutlined v-if="!collapsed && item.children?.length" class="arrow" />
            </div>

            <!-- 子项列表（折叠态下隐藏） -->
            <div
                v-if="!collapsed && item.children?.length"
                class="sub-list"
                :class="{ open: isExpanded(item.key) }"
            >
                <div class="sub-list-inner">
                    <div
                        v-for="child in item.children"
                        :key="child.key"
                        class="nav-item sub-item"
                        :class="{ active: selectedKey === child.key, disabled: child.disabled }"
                        @click="handleClick(child)"
                    >
                        <component v-if="child.icon" :is="child.icon" class="icon" />
                        <span class="label">{{ child.label }}</span>
                        <span v-if="child.badge !== undefined" class="badge">{{ child.badge }}</span>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>

.nav-items {
    display: flex;
    flex-direction: column;
}

.nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    margin-bottom: 2px;
    border-radius: 6px;
    font-size: 14px;
    color: var(--text-secondary);
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
    user-select: none;
}

.nav-item:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}

.nav-item.active {
    background-color: var(--brand-subtle);
    color: var(--brand);
    font-weight: 500;
}

/* 子项被选中时，父级仅加重文字颜色，不抢占选中态 */
.nav-item.child-active {
    color: var(--text-primary);
}

.nav-item.child-active .icon {
    opacity: 1;
}

.nav-item.disabled,
.nav-item.disabled:hover {
    background-color: transparent;
    color: var(--text-disabled);
    cursor: not-allowed;
}

.icon {
    width: 16px;
    height: 16px;
    flex-shrink: 0;
    opacity: 0.7;
}

.nav-item.active .icon {
    opacity: 1;
}

.label {
    flex: 1;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
}

.badge {
    padding: 1px 7px;
    border-radius: 10px;
    background-color: var(--bg-muted);
    color: var(--text-tertiary);
    font-size: 12px;
    line-height: 18px;
}

.nav-item.active .badge {
    background-color: var(--brand);
    color: #fff;
}

.arrow {
    font-size: 10px;
    opacity: 0.6;
    transition: transform 0.2s;
}

.nav-item.expanded .arrow {
    transform: rotate(180deg);
}

/* 子项容器：grid-template-rows 0fr → 1fr 实现高度过渡 */
.sub-list {
    display: grid;
    grid-template-rows: 0fr;
    transition: grid-template-rows 0.2s ease;
}

.sub-list.open {
    grid-template-rows: 1fr;
}

.sub-list-inner {
    overflow: hidden;
    min-height: 0;
}

/* 子项缩进，与父级文字对齐 */
.nav-item.sub-item {
    padding-left: 38px;
    font-size: 13px;
}

/* 折叠态：只显示图标，居中显示 */
.nav-items.collapsed .nav-item {
    justify-content: center;
    padding: 8px 0;
}

</style>
