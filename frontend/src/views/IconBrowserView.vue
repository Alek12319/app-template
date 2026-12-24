<script setup lang="ts">
import { computed, ref } from 'vue'
import * as Icons from '@ant-design/icons-vue'
import { CheckOutlined, SearchOutlined } from '@ant-design/icons-vue'
import PageContainer from '../components/PageContainer.vue'

type Variant = 'all' | 'outlined' | 'filled' | 'twoTone'

const variantOptions: { label: string; value: Variant }[] = [
    { label: '全部', value: 'all' },
    { label: '线框', value: 'outlined' },
    { label: '实心', value: 'filled' },
    { label: '双色', value: 'twoTone' },
]

// 图标包中导出的非图标组件，需要排除
const EXCLUDED = new Set(['AntdIcon', 'Icon', 'IconBase', 'IconProvider'])

/** 全部图标 [组件名, 组件] */
const allIcons = Object.entries(Icons).filter(
    ([name, value]) => /^[A-Z]/.test(name) && !EXCLUDED.has(name) && !!value,
)

const keyword = ref('')
const variant = ref<Variant>('all')

/** 按关键词 + 风格筛选后的图标 */
const filteredIcons = computed(() => {
    const kw = keyword.value.trim().toLowerCase()
    return allIcons.filter(([name]) => {
        if (variant.value === 'outlined' && !name.endsWith('Outlined')) return false
        if (variant.value === 'filled' && !name.endsWith('Filled')) return false
        if (variant.value === 'twoTone' && !name.endsWith('TwoTone')) return false
        return !kw || name.toLowerCase().includes(kw)
    })
})

/* ---------- 复制组件名 ---------- */

const copiedName = ref('')
let copyTimer: number | undefined

async function copyName(name: string) {
    try {
        await navigator.clipboard.writeText(name)
    } catch {
        // clipboard API 不可用时的降级方案
        const textarea = document.createElement('textarea')
        textarea.value = name
        document.body.appendChild(textarea)
        textarea.select()
        document.execCommand('copy')
        document.body.removeChild(textarea)
    }
    copiedName.value = name
    clearTimeout(copyTimer)
    copyTimer = setTimeout(() => (copiedName.value = ''), 1500)
}

</script>

<template>
    <PageContainer title="图标库" description="Ant Design Vue 全部图标，点击卡片即可复制组件名。">
        <!-- 工具栏：搜索 + 风格筛选 -->
        <div class="icon-toolbar">
            <div class="search-box">
                <SearchOutlined class="search-icon" />
                <input v-model="keyword" class="search-input" placeholder="搜索图标名称，如 account" />
            </div>

            <div class="variant-filter">
                <button
                    v-for="opt in variantOptions"
                    :key="opt.value"
                    class="variant-btn"
                    :class="{ active: variant === opt.value }"
                    @click="variant = opt.value"
                >
                    {{ opt.label }}
                </button>
            </div>

            <span class="icon-count">{{ filteredIcons.length }} / {{ allIcons.length }}</span>
        </div>

        <!-- 图标网格 -->
        <div class="icon-grid">
            <div
                v-for="[name, icon] in filteredIcons"
                :key="name"
                class="icon-card"
                :title="name"
                @click="copyName(name)"
            >
                <component :is="icon" class="icon" />
                <span class="icon-name">{{ name }}</span>
                <span v-if="copiedName === name" class="copied">
                    <CheckOutlined /> 已复制
                </span>
            </div>

            <div v-if="!filteredIcons.length" class="empty">没有匹配的图标</div>
        </div>
    </PageContainer>
</template>

<style scoped>

.icon-toolbar {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 16px;
}

.search-box {
    position: relative;
    width: 240px;
}

.search-icon {
    position: absolute;
    top: 50%;
    left: 10px;
    transform: translateY(-50%);
    font-size: 13px;
    color: var(--text-tertiary);
    pointer-events: none;
}

.search-input {
    width: 100%;
    height: 32px;
    padding: 0 10px 0 30px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-surface);
    color: var(--text-primary);
    font-size: 13px;
    outline: none;
    transition: border-color 0.15s, box-shadow 0.15s;
}

.search-input::placeholder {
    color: var(--text-tertiary);
}

.search-input:focus {
    border-color: var(--brand);
    box-shadow: 0 0 0 2px var(--brand-subtle);
}

.variant-filter {
    display: flex;
    gap: 2px;
    padding: 2px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
}

.variant-btn {
    padding: 4px 12px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--text-secondary);
    font-size: 12px;
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
}

.variant-btn:hover {
    color: var(--text-primary);
}

.variant-btn.active {
    background-color: var(--brand-subtle);
    color: var(--brand);
    font-weight: 500;
}

.icon-count {
    margin-left: auto;
    font-size: 12px;
    color: var(--text-tertiary);
}

.icon-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
    gap: 8px;
}

.icon-card {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 14px 8px 10px;
    border: 1px solid var(--border-subtle);
    border-radius: 8px;
    cursor: pointer;
    transition: border-color 0.15s, box-shadow 0.15s, transform 0.15s;
}

.icon-card:hover {
    border-color: var(--brand-border);
    box-shadow: var(--shadow-md);
    transform: translateY(-1px);
}

.icon-card:active {
    transform: translateY(0);
}

.icon {
    font-size: 22px;
    color: var(--text-primary);
}

.icon-name {
    max-width: 100%;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-size: 11px;
    color: var(--text-tertiary);
}

.icon-card:hover .icon-name {
    color: var(--brand);
}

/* 复制成功角标 */
.copied {
    position: absolute;
    top: 4px;
    right: 4px;
    padding: 1px 6px;
    border-radius: 4px;
    background-color: var(--success);
    color: #fff;
    font-size: 10px;
    line-height: 16px;
}

.empty {
    grid-column: 1 / -1;
    padding: 40px 0;
    text-align: center;
    font-size: 13px;
    color: var(--text-tertiary);
}

</style>
