<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Browser } from '@wailsio/runtime'
import { docs, getDoc, renderMarkdown } from '../composables/useDocs'
import '../assets/markdown.css'

const route = useRoute()
const router = useRouter()

const current = computed(() => getDoc(String(route.params.name ?? '')) ?? docs[0])
const html = computed(() => (current.value ? renderMarkdown(current.value.source) : ''))

// 无参数访问 /docs 时，重定向到第一篇文档
if (!route.params.name && docs[0]) {
    router.replace({ name: 'docs', params: { name: docs[0].name } })
}

function openDoc(name: string) {
    router.push({ name: 'docs', params: { name } })
}

/* 拦截内容区链接点击：
   - 页内锚点（#xxx）→ 平滑滚动到对应标题
   - 指向其他 md 文档 → 应用内路由跳转
   - 外部链接 → 系统浏览器打开 */
function onContentClick(e: MouseEvent) {
    const link = (e.target as HTMLElement).closest('a')
    if (!link) return
    const href = link.getAttribute('href') ?? ''
    if (!href) return

    if (href.startsWith('#')) {
        e.preventDefault()
        document.getElementById(decodeURIComponent(href.slice(1)))
            ?.scrollIntoView({ behavior: 'smooth' })
        return
    }

    if (href.endsWith('.md')) {
        e.preventDefault()
        const name = href.replace(/^\.\//, '').replace(/\.md$/, '')
        if (getDoc(name)) openDoc(name)
        return
    }

    if (/^https?:\/\//.test(href)) {
        e.preventDefault()
        Browser.OpenURL(href)
    }
}
</script>

<template>
    <div class="docs-layout">
        <aside class="docs-sidebar">
            <div class="docs-sidebar-title">文档</div>
            <button
                v-for="doc in docs"
                :key="doc.name"
                class="docs-nav-item"
                :class="{ active: current?.name === doc.name }"
                @click="openDoc(doc.name)"
            >
                {{ doc.title }}
            </button>
        </aside>

        <!-- 内容区样式由 markdown.css 的 .markdown-body 全局控制 -->
        <article class="markdown-body" @click="onContentClick" v-html="html" />
    </div>
</template>

<style scoped>
.docs-layout {
    display: flex;
    gap: 32px;
    align-items: flex-start;
    min-height: 100%;
}

.docs-sidebar {
    position: sticky;
    top: 0;
    width: 160px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.docs-sidebar-title {
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--text-tertiary);
    padding: 0 8px 8px;
}

.docs-nav-item {
    text-align: left;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    font-size: 13px;
    padding: 6px 8px;
    border-radius: 4px;
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
}

.docs-nav-item:hover {
    background-color: var(--bg-hover);
    color: var(--text-primary);
}

.docs-nav-item.active {
    background-color: var(--bg-active);
    color: var(--text-primary);
    font-weight: 500;
}

.markdown-body {
    flex: 1;
    min-width: 0;
}
</style>
