<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { ref, watch } from 'vue'
import {
    AppstoreOutlined,
    BookOutlined,
    ControlOutlined,
    DashboardOutlined,
    FolderOutlined,
    GlobalOutlined,
    SettingOutlined,
    UnorderedListOutlined,
    InboxOutlined,
    LineChartOutlined,
    MenuFoldOutlined,
    MenuUnfoldOutlined,
} from '@ant-design/icons-vue'
import ToolBar from './ToolBar.vue';
import NavItems from './NavItems.vue';
import type { NavItemData } from './NavItems.vue';

const router = useRouter()
const route = useRoute()

// 导航数据：key 与路由 name 一一对应
const navItems: NavItemData[] = [
    { key: 'dashboard', label: '仪表盘', icon: DashboardOutlined },
    { key: 'icons', label: '图标库', icon: AppstoreOutlined },
    { key: 'docs', label: '文档', icon: BookOutlined },
    { key: 'controls', label: '控件演示', icon: ControlOutlined },
    { key: 'stream', label: '推流演示', icon: LineChartOutlined },
    { key: 'remote', label: '远程页面', icon: GlobalOutlined },
    {
        key: 'projects',
        label: '项目管理',
        icon: FolderOutlined,
        badge: 12,
        children: [
            { key: 'projects-list', label: '项目列表', icon: UnorderedListOutlined },
            { key: 'projects-archived', label: '已归档', icon: InboxOutlined },
        ],
    },
    { key: 'settings', label: '设置', icon: SettingOutlined },
]

// 当前选中的导航项，与当前路由保持一致
const curKey = ref<string>(String(route.name ?? 'dashboard'))

// 路由变化 → 同步导航选中态（如浏览器前进/后退）
watch(() => route.name, name => {
    if (name) curKey.value = String(name)
})

// 导航选中 → 路由跳转
watch(curKey, key => {
    if (key && key !== route.name) router.push({ name: key })
})

// 左侧导航是否折叠
const navCollapsed = ref(false)

</script>

<template>
    <div class="main-layout">
        <div class="toolbar">
            <ToolBar />
        </div>
        <div class="content">
            <nav class="left-side-nav" :class="{ collapsed: navCollapsed }">
                <div class="nav-header">
                    <span v-if="!navCollapsed" class="nav-group-title">主菜单</span>
                    <button class="nav-toggle" @click="navCollapsed = !navCollapsed">
                        <MenuUnfoldOutlined v-if="navCollapsed" />
                        <MenuFoldOutlined v-else />
                    </button>
                </div>
                <NavItems
                    :items="navItems"
                    v-model:selected-key="curKey"
                    :collapsed="navCollapsed"
                />
            </nav>
            <main class="page-view">
                <router-view />
            </main>
        </div>

    </div>
</template>

<style scoped>

.main-layout{
    height: 100%;
    display: flex;
    flex-direction: column;
    /* margin-left: 16px;
    margin-right: 16px; */
    
}

.toolbar{
    height: 40px;
    background-color: transparent;
    --wails-draggable: drag;
    user-select: none;
    flex-shrink: 0;
}

.content{
  margin: 16px;
  flex: 1;
  display: flex;
  gap: 16px;              /* ← 加间距，别靠 margin */
  min-height: 0;          /* ← 关键！flex 子项滚动必需 */
}

.left-side-nav {
  width: 200px;
  flex-shrink: 0;
  padding-right: 8px;
  overflow: hidden;
  transition: width 0.2s ease;
}

/* 折叠态：收窄为图标栏 */
.left-side-nav.collapsed {
  width: 48px;
  padding-right: 0;
}

.nav-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 8px 4px 12px;
}

.left-side-nav.collapsed .nav-header {
  justify-content: center;
  padding: 8px 0 4px;
}

.nav-group-title {
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--text-tertiary);
}

.nav-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: var(--text-tertiary);
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;
}

.nav-toggle:hover {
  background-color: var(--bg-hover);
  color: var(--text-primary);
}

.page-view {
  flex: 1;
  min-width: 0;
  background-color: var(--bg-surface);
  border: 1px solid var(--border-default);
  border-radius: 8px;
  box-shadow: var(--shadow-sm);
  padding: 20px;
  overflow-y: auto;
}

</style>
