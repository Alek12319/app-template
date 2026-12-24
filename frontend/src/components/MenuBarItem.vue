<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

/** 菜单项数据结构 */
export interface MenuEntry {
    /** 唯一标识 */
    key: string
    /** 显示文本 */
    label: string
    /** 快捷键提示，如 Ctrl+S */
    shortcut?: string
    /** 是否禁用 */
    disabled?: boolean
    /** 是否为分隔线（此时其他字段无效） */
    divider?: boolean
}

defineProps<{
    /** 菜单标题，如“文件” */
    title: string
    /** 下拉菜单内容 */
    items?: MenuEntry[]
}>()

const emit = defineEmits<{
    /** 选中某个菜单项时触发 */
    select: [entry: MenuEntry]
}>()

const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)

function toggle() {
    open.value = !open.value
}

// 点击组件外部时关闭下拉菜单
function onDocumentClick(e: MouseEvent) {
    if (open.value && rootEl.value && !rootEl.value.contains(e.target as Node)) {
        open.value = false
    }
}

onMounted(() => document.addEventListener('click', onDocumentClick))
onBeforeUnmount(() => document.removeEventListener('click', onDocumentClick))

function handleClick(entry: MenuEntry) {
    if (entry.divider || entry.disabled) return
    emit('select', entry)
    open.value = false
}

</script>

<template>
    <div ref="rootEl" class="menu-bar-item">
        <button class="menu-title" :class="{ open }" @click="toggle">
            {{ title }}
        </button>

        <!-- 下拉菜单 -->
        <div v-if="open" class="menu-dropdown">
            <template v-for="entry in items" :key="entry.key">
                <div v-if="entry.divider" class="menu-divider" />
                <div
                    v-else
                    class="menu-entry"
                    :class="{ disabled: entry.disabled }"
                    @click="handleClick(entry)"
                >
                    <span class="entry-label">{{ entry.label }}</span>
                    <span v-if="entry.shortcut" class="entry-shortcut">{{ entry.shortcut }}</span>
                </div>
            </template>
        </div>
    </div>
</template>

<style scoped>

.menu-bar-item {
    position: relative;
}

.menu-title {
    position: relative;
    padding: 4px 8px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--text-secondary);
    font-size: 13px;
    cursor: pointer;
    transition: color 0.15s, background-color 0.15s;
}

.menu-title:hover,
.menu-title.open {
    color: var(--text-primary);
}

.menu-title.open {
    background-color: var(--bg-hover);
}

/* 下划线：默认缩放隐藏，hover / 打开时从中间展开 */
.menu-title::after {
    content: '';
    position: absolute;
    left: 8px;
    right: 8px;
    bottom: 0;
    height: 2px;
    border-radius: 1px;
    background-color: var(--brand);
    transform: scaleX(0);
    transform-origin: center;
    transition: transform 0.15s;
}

.menu-title:hover::after,
.menu-title.open::after {
    transform: scaleX(1);
}

.menu-dropdown {
    position: absolute;
    top: 100%;
    left: 0;
    z-index: 100;
    min-width: 180px;
    padding: 4px;
    background-color: var(--bg-elevated);
    border: 1px solid var(--border-default);
    border-radius: 8px;
    box-shadow: var(--shadow-lg);
}

.menu-entry {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 24px;
    padding: 6px 10px;
    border-radius: 4px;
    font-size: 13px;
    color: var(--text-primary);
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
}

.menu-entry:hover {
    background-color: var(--brand-subtle);
    color: var(--brand);
}

.menu-entry.disabled,
.menu-entry.disabled:hover {
    background-color: transparent;
    color: var(--text-disabled);
    cursor: not-allowed;
}

.entry-shortcut {
    font-size: 12px;
    color: var(--text-tertiary);
}

.menu-divider {
    height: 1px;
    margin: 4px 8px;
    background-color: var(--border-default);
}

</style>
